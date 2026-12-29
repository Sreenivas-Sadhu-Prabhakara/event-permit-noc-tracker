package main

import (
	"bytes"
	"encoding/json"
	"io/fs"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"

	"github.com/sreenivas-sadhu-prabhakara/event-permit-noc-tracker/internal/events"
)

func newTestServer(t *testing.T) *Server {
	t.Helper()
	dir := t.TempDir()
	store, err := OpenStore(filepath.Join(dir, "data.json"))
	if err != nil {
		t.Fatal(err)
	}
	return NewServer(store, fs.FS(os.DirFS(t.TempDir())))
}

func do(t *testing.T, s *Server, method, path string, body any) *httptest.ResponseRecorder {
	t.Helper()
	var r *http.Request
	if body != nil {
		raw, _ := json.Marshal(body)
		r = httptest.NewRequest(method, path, bytes.NewReader(raw))
	} else {
		r = httptest.NewRequest(method, path, nil)
	}
	w := httptest.NewRecorder()
	s.ServeHTTP(w, r)
	return w
}

// A full flow: create an event, pull the state, add the whole starting list,
// grant the fire NOC, and read the board and verdict back.
func TestServerFlow(t *testing.T) {
	s := newTestServer(t)

	w := do(t, s, "PUT", "/api/event", events.Event{Name: "Rao wedding", City: "Pune", Date: events.MustParseDate("2027-01-20")})
	if w.Code != 200 {
		t.Fatalf("put event: %d %s", w.Code, w.Body)
	}
	var ev events.Event
	_ = json.Unmarshal(w.Body.Bytes(), &ev)
	if ev.ID == "" {
		t.Fatal("event got no id")
	}

	w = do(t, s, "POST", "/api/preset?event="+ev.ID, nil)
	if w.Code != 200 {
		t.Fatalf("add preset: %d %s", w.Code, w.Body)
	}
	var added addPresetResponse
	_ = json.Unmarshal(w.Body.Bytes(), &added)
	if len(added.Added) != 5 {
		t.Fatalf("starting list should add 5 permits, got %d", len(added.Added))
	}

	// board/verdict before granting anything
	w = do(t, s, "GET", "/api/event?id="+ev.ID, nil)
	var er eventResponse
	_ = json.Unmarshal(w.Body.Bytes(), &er)
	if er.Verdict.Status != "blocked" {
		t.Errorf("nothing granted yet: expected blocked, got %q", er.Verdict.Status)
	}
	if len(er.Rows) != 5 {
		t.Errorf("board should have 5 rows, got %d", len(er.Rows))
	}

	// grant them all
	for _, tmpl := range events.BuiltInTemplates() {
		p := tmpl
		perm := events.Permit{Kind: p.Kind, Label: p.Label, Blocking: p.Blocking, LeadDays: p.LeadDays, Stage: events.StageGranted}
		w = do(t, s, "PUT", "/api/permit?event="+ev.ID, perm)
		if w.Code != 200 {
			t.Fatalf("grant %s: %d %s", p.Kind, w.Code, w.Body)
		}
	}
	w = do(t, s, "GET", "/api/event?id="+ev.ID, nil)
	_ = json.Unmarshal(w.Body.Bytes(), &er)
	if er.Verdict.Status != "clear" {
		t.Errorf("all granted: expected clear, got %q (%s)", er.Verdict.Status, er.Verdict.Headline)
	}
	if er.Verdict.GapCount != 0 {
		t.Errorf("all five built-ins present: GapCount should be 0, got %d", er.Verdict.GapCount)
	}
}

// R11: asking for an event that does not exist is an error, never a cheerful
// empty board that reads as "all clear".
func TestServerUnknownEventIsError(t *testing.T) {
	s := newTestServer(t)
	w := do(t, s, "GET", "/api/event?id=nope", nil)
	if w.Code != http.StatusNotFound {
		t.Errorf("unknown event should 404, got %d", w.Code)
	}
	w = do(t, s, "GET", "/api/board.csv?event=nope", nil)
	if w.Code != http.StatusNotFound {
		t.Errorf("CSV for unknown event should 404, got %d", w.Code)
	}
}

func TestServerRejectsBadBody(t *testing.T) {
	s := newTestServer(t)
	// unknown field is rejected (DisallowUnknownFields)
	r := httptest.NewRequest("PUT", "/api/event", bytes.NewReader([]byte(`{"name":"X","bogus":1}`)))
	w := httptest.NewRecorder()
	s.ServeHTTP(w, r)
	if w.Code != http.StatusBadRequest {
		t.Errorf("unknown field should be refused, got %d", w.Code)
	}
}

func TestServerCSVExport(t *testing.T) {
	s := newTestServer(t)
	w := do(t, s, "PUT", "/api/event", events.Event{Name: "Gig", Date: events.MustParseDate("2027-03-01")})
	var ev events.Event
	_ = json.Unmarshal(w.Body.Bytes(), &ev)
	_ = do(t, s, "POST", "/api/preset?event="+ev.ID, nil)

	w = do(t, s, "GET", "/api/board.csv?event="+ev.ID, nil)
	if w.Code != 200 || w.Header().Get("Content-Type") != "text/csv; charset=utf-8" {
		t.Fatalf("csv export: %d %q", w.Code, w.Header().Get("Content-Type"))
	}
	if !bytes.Contains(w.Body.Bytes(), []byte("event,city,venue")) {
		t.Errorf("csv missing header: %s", w.Body.String())
	}
}
