package main

import (
	"encoding/json"
	"fmt"
	"io"
	"io/fs"
	"net/http"
	"strings"

	"github.com/sreenivas-sadhu-prabhakara/event-permit-noc-tracker/internal/events"
)

// maxBodyBytes caps every request body. The interface never sends anything
// large; this is generous for the register of one event.
const maxBodyBytes = 2 << 20 // 2 MiB

// Server wires the local web interface and the JSON API over one Store.
// Everything is same-origin: the interface is served from the binary and talks
// to /api on the same loopback address. There is no other origin and no
// outbound request of any kind.
type Server struct {
	store *Store
	ui    fs.FS
	mux   *http.ServeMux
}

// NewServer builds the router.
func NewServer(store *Store, ui fs.FS) *Server {
	s := &Server{store: store, ui: ui, mux: http.NewServeMux()}
	s.routes()
	return s
}

func (s *Server) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("X-Content-Type-Options", "nosniff")
	w.Header().Set("Referrer-Policy", "no-referrer")
	w.Header().Set("Cache-Control", "no-store")
	s.mux.ServeHTTP(w, r)
}

func (s *Server) routes() {
	s.mux.Handle("GET /", http.FileServerFS(s.ui))

	s.mux.HandleFunc("GET /api/state", s.handleState)
	s.mux.HandleFunc("GET /api/event", s.handleEvent)
	s.mux.HandleFunc("GET /api/board.csv", s.handleExportCSV)

	s.mux.HandleFunc("PUT /api/event", s.handlePutEvent)
	s.mux.HandleFunc("DELETE /api/event", s.handleDeleteEvent)
	s.mux.HandleFunc("PUT /api/permit", s.handlePutPermit)
	s.mux.HandleFunc("DELETE /api/permit", s.handleDeletePermit)
	s.mux.HandleFunc("POST /api/preset", s.handleAddPreset)
	s.mux.HandleFunc("PUT /api/doc", s.handlePutDoc)
	s.mux.HandleFunc("PUT /api/settings", s.handlePutSettings)
	s.mux.HandleFunc("PUT /api/city", s.handlePutCity)
	s.mux.HandleFunc("DELETE /api/city", s.handleDeleteCity)
}

// ---------- reads ----------

type stageInfo struct {
	Code  events.Stage `json:"code"`
	Label string       `json:"label"`
}

type eventSummary struct {
	Event         events.Event `json:"event"`
	PermitCount   int          `json:"permitCount"`
	VerdictStatus string       `json:"verdictStatus"`
	VerdictColour string       `json:"verdictColour"`
}

type stateResponse struct {
	Today       events.Date             `json:"today"`
	DataFile    string                  `json:"dataFile"`
	Settings    events.Settings         `json:"settings"`
	Stages      []stageInfo             `json:"stages"`
	BuiltInName string                  `json:"builtInName"`
	BuiltIn     []events.PermitTemplate `json:"builtIn"`
	Cities      []events.City           `json:"cities"`
	Events      []eventSummary          `json:"events"`
	Defaults    struct {
		LeadDays    int `json:"leadDays"`
		DueSoonDays int `json:"dueSoonDays"`
	} `json:"defaults"`
}

func (s *Server) handleState(w http.ResponseWriter, r *http.Request) {
	asOf, err := asOfParam(r)
	if err != nil {
		writeError(w, http.StatusBadRequest, err)
		return
	}
	out := stateResponse{
		Today:       events.Today(),
		DataFile:    s.store.Path(),
		BuiltInName: events.BuiltInListName,
		BuiltIn:     events.BuiltInTemplates(),
		Events:      []eventSummary{},
		Cities:      []events.City{},
	}
	out.Defaults.LeadDays = events.DefaultLeadDays
	out.Defaults.DueSoonDays = events.DefaultDueSoonDays
	for _, st := range events.AllStages() {
		out.Stages = append(out.Stages, stageInfo{Code: st, Label: st.Label()})
	}
	s.store.Read(func(reg *events.Register) {
		out.Settings = reg.Settings
		out.Cities = append(out.Cities, reg.Cities...)
		for _, e := range reg.SortedEvents() {
			v, _ := reg.VerdictFor(e.ID, asOf)
			out.Events = append(out.Events, eventSummary{
				Event:         e,
				PermitCount:   len(e.Permits),
				VerdictStatus: v.Status,
				VerdictColour: v.Colour,
			})
		}
	})
	writeJSON(w, http.StatusOK, out)
}

type eventResponse struct {
	Event   events.Event            `json:"event"`
	AsOf    events.Date             `json:"asOf"`
	Rows    []events.BoardRow       `json:"rows"`
	Counts  events.Counts           `json:"counts"`
	Verdict events.Verdict          `json:"verdict"`
	Gaps    []events.PermitTemplate `json:"gaps"`
}

func (s *Server) handleEvent(w http.ResponseWriter, r *http.Request) {
	id := strings.TrimSpace(r.URL.Query().Get("id"))
	if id == "" {
		writeError(w, http.StatusBadRequest, fmt.Errorf("which event? pass ?id="))
		return
	}
	asOf, err := asOfParam(r)
	if err != nil {
		writeError(w, http.StatusBadRequest, err)
		return
	}
	var out eventResponse
	var found bool
	s.store.Read(func(reg *events.Register) {
		e, ok := reg.Event(id)
		if !ok {
			return
		}
		found = true
		out.Event = e
		out.AsOf = asOf
		out.Rows = reg.Board(id, asOf)
		out.Counts = events.Summarise(out.Rows)
		out.Verdict, _ = reg.VerdictFor(id, asOf)
		out.Gaps = reg.Gaps(id)
	})
	if !found {
		writeError(w, http.StatusNotFound, fmt.Errorf("no event with id %q", id))
		return
	}
	if out.Rows == nil {
		out.Rows = []events.BoardRow{}
	}
	if out.Gaps == nil {
		out.Gaps = []events.PermitTemplate{}
	}
	writeJSON(w, http.StatusOK, out)
}

func (s *Server) handleExportCSV(w http.ResponseWriter, r *http.Request) {
	id := strings.TrimSpace(r.URL.Query().Get("event"))
	asOf, err := asOfParam(r)
	if err != nil {
		writeError(w, http.StatusBadRequest, err)
		return
	}
	// Check the event exists before we commit the status line to a 200.
	var exists bool
	s.store.Read(func(reg *events.Register) { _, exists = reg.Event(id) })
	if !exists {
		writeError(w, http.StatusNotFound, fmt.Errorf("no event with id %q", id))
		return
	}
	w.Header().Set("Content-Type", "text/csv; charset=utf-8")
	w.Header().Set("Content-Disposition", `attachment; filename="permit-board.csv"`)
	s.store.Read(func(reg *events.Register) {
		_ = reg.WriteBoardCSV(w, id, asOf)
	})
}

// ---------- writes ----------

func (s *Server) handlePutEvent(w http.ResponseWriter, r *http.Request) {
	var in events.Event
	if err := decodeBody(r, &in); err != nil {
		writeError(w, http.StatusBadRequest, err)
		return
	}
	var saved events.Event
	if err := s.store.Write(func(reg *events.Register) error {
		var err error
		saved, err = reg.PutEvent(in)
		return err
	}); err != nil {
		writeError(w, http.StatusBadRequest, err)
		return
	}
	writeJSON(w, http.StatusOK, saved)
}

func (s *Server) handleDeleteEvent(w http.ResponseWriter, r *http.Request) {
	id := strings.TrimSpace(r.URL.Query().Get("id"))
	if err := s.store.Write(func(reg *events.Register) error {
		if !reg.RemoveEvent(id) {
			return fmt.Errorf("no event with id %q", id)
		}
		return nil
	}); err != nil {
		writeError(w, http.StatusNotFound, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"removed": id})
}

func (s *Server) handlePutPermit(w http.ResponseWriter, r *http.Request) {
	event := strings.TrimSpace(r.URL.Query().Get("event"))
	var in events.Permit
	if err := decodeBody(r, &in); err != nil {
		writeError(w, http.StatusBadRequest, err)
		return
	}
	var saved events.Permit
	if err := s.store.Write(func(reg *events.Register) error {
		var err error
		saved, err = reg.PutPermit(event, in)
		return err
	}); err != nil {
		writeError(w, http.StatusBadRequest, err)
		return
	}
	writeJSON(w, http.StatusOK, saved)
}

func (s *Server) handleDeletePermit(w http.ResponseWriter, r *http.Request) {
	event := strings.TrimSpace(r.URL.Query().Get("event"))
	kind := strings.TrimSpace(r.URL.Query().Get("kind"))
	if err := s.store.Write(func(reg *events.Register) error {
		if !reg.RemovePermit(event, kind) {
			return fmt.Errorf("no permit %q on event %q", kind, event)
		}
		return nil
	}); err != nil {
		writeError(w, http.StatusNotFound, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"removed": kind})
}

type addPresetResponse struct {
	Added []events.Permit `json:"added"`
}

func (s *Server) handleAddPreset(w http.ResponseWriter, r *http.Request) {
	event := strings.TrimSpace(r.URL.Query().Get("event"))
	query := r.URL.Query()
	out := addPresetResponse{Added: []events.Permit{}}

	// One built-in template by kind, or a whole starting list by name.
	if kind := strings.TrimSpace(query.Get("kind")); kind != "" {
		var template events.PermitTemplate
		var found bool
		for _, t := range events.BuiltInTemplates() {
			if t.Kind == kind {
				template, found = t, true
				break
			}
		}
		if !found {
			writeError(w, http.StatusBadRequest, fmt.Errorf("no built-in permit called %q", kind))
			return
		}
		if err := s.store.Write(func(reg *events.Register) error {
			added, err := reg.AddTemplate(event, template)
			if err != nil {
				return err
			}
			out.Added = append(out.Added, added)
			return nil
		}); err != nil {
			writeError(w, http.StatusBadRequest, err)
			return
		}
		writeJSON(w, http.StatusOK, out)
		return
	}

	list := strings.TrimSpace(query.Get("list"))
	if list == "" {
		list = events.BuiltInListName
	}
	if err := s.store.Write(func(reg *events.Register) error {
		added, err := reg.AddStartingList(event, list)
		if err != nil {
			return err
		}
		out.Added = append(out.Added, added...)
		return nil
	}); err != nil {
		writeError(w, http.StatusBadRequest, err)
		return
	}
	writeJSON(w, http.StatusOK, out)
}

type docRequest struct {
	Event string `json:"event"`
	Kind  string `json:"kind"`
	Index int    `json:"index"`
	Have  bool   `json:"have"`
}

func (s *Server) handlePutDoc(w http.ResponseWriter, r *http.Request) {
	var in docRequest
	if err := decodeBody(r, &in); err != nil {
		writeError(w, http.StatusBadRequest, err)
		return
	}
	if err := s.store.Write(func(reg *events.Register) error {
		return reg.SetDoc(in.Event, in.Kind, in.Index, in.Have)
	}); err != nil {
		writeError(w, http.StatusBadRequest, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]bool{"ok": true})
}

func (s *Server) handlePutSettings(w http.ResponseWriter, r *http.Request) {
	var in events.Settings
	if err := decodeBody(r, &in); err != nil {
		writeError(w, http.StatusBadRequest, err)
		return
	}
	if err := s.store.Write(func(reg *events.Register) error {
		reg.Settings = in
		reg.Normalise()
		return nil
	}); err != nil {
		writeError(w, http.StatusBadRequest, err)
		return
	}
	s.handleState(w, r)
}

func (s *Server) handlePutCity(w http.ResponseWriter, r *http.Request) {
	var in events.City
	if err := decodeBody(r, &in); err != nil {
		writeError(w, http.StatusBadRequest, err)
		return
	}
	if err := s.store.Write(func(reg *events.Register) error {
		return reg.PutCity(in)
	}); err != nil {
		writeError(w, http.StatusBadRequest, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"saved": in.Name})
}

func (s *Server) handleDeleteCity(w http.ResponseWriter, r *http.Request) {
	name := strings.TrimSpace(r.URL.Query().Get("name"))
	if err := s.store.Write(func(reg *events.Register) error {
		kept := reg.Cities[:0]
		removed := false
		for _, c := range reg.Cities {
			if c.Name == name {
				removed = true
				continue
			}
			kept = append(kept, c)
		}
		reg.Cities = kept
		if !removed {
			return fmt.Errorf("no saved list called %q", name)
		}
		return nil
	}); err != nil {
		writeError(w, http.StatusNotFound, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"removed": name})
}

// ---------- plumbing ----------

// asOfParam reads the day being asked about. The interface normally leaves it
// off and gets today, but it can be set to look ahead — "where will we be on
// the 20th?" — or back.
func asOfParam(r *http.Request) (events.Date, error) {
	raw := strings.TrimSpace(r.URL.Query().Get("asOf"))
	if raw == "" {
		return events.Today(), nil
	}
	parsed, err := events.ParseDate(raw)
	if err != nil {
		return events.Date{}, err
	}
	if parsed.Zero() {
		return events.Today(), nil
	}
	return parsed, nil
}

func decodeBody(r *http.Request, target any) error {
	decoder := json.NewDecoder(io.LimitReader(r.Body, maxBodyBytes))
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(target); err != nil {
		return fmt.Errorf("could not read the request: %w", err)
	}
	return nil
}

func writeJSON(w http.ResponseWriter, status int, payload any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	encoder := json.NewEncoder(w)
	encoder.SetEscapeHTML(true)
	_ = encoder.Encode(payload)
}

func writeError(w http.ResponseWriter, status int, err error) {
	writeJSON(w, status, map[string]string{"error": err.Error()})
}
