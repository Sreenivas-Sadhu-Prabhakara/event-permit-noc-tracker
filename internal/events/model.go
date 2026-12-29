package events

import "strings"

// DocItem is one line of a permit's document checklist: a paper the office asks
// for, and whether the user has it in hand yet. The document names are the
// tool's own suggestion, not any office's published list; the user edits them.
type DocItem struct {
	Name string `json:"name"`
	Have bool   `json:"have"`
}

// Permit is one permission being tracked for one event.
//
// No certificate is ever uploaded or stored. RefNo and the document checklist
// are notes in the user's own words; the paper itself lives wherever they keep
// it, and this tool never reads it.
type Permit struct {
	// Kind is the short code, unique within one event. Label is what the paper
	// is actually called.
	Kind  string `json:"kind"`
	Label string `json:"label"`

	// Authority is the office that issues it. Link is an official application
	// URL as PLAIN TEXT for the user to open themselves — the tool makes no
	// outbound request of any kind and never follows it.
	Authority string `json:"authority"`
	Link      string `json:"link"`

	// Blocking marks a permit without which holding the event is unlawful,
	// rather than merely untidy. It is a default the user should confirm for
	// their own event; it is what the event verdict turns on.
	Blocking bool `json:"blocking"`

	// LeadDays is how many days before the event the application must be in,
	// used to work the apply-by date backwards. A convention, not a published
	// standard — editable per permit.
	LeadDays int `json:"leadDays"`

	Stage     Stage `json:"stage"`
	AppliedOn Date  `json:"appliedOn"`
	DecidedOn Date  `json:"decidedOn"`

	RefNo string    `json:"refNo"`
	Docs  []DocItem `json:"docs"`
	Notes string    `json:"notes"`

	// Unverified marks a permit whose rule, lead time or very applicability the
	// tool could not confirm — true for everything that came from a built-in
	// starting list. The board shows it, so an unconfirmed figure is never
	// presented as settled. Source holds any citation the tool can stand
	// behind.
	Unverified bool   `json:"unverified"`
	Source     string `json:"source"`

	// FromPreset records that the permit began as a built-in template.
	FromPreset bool `json:"fromPreset"`
}

// Event is one occasion — a wedding, a concert, a conference — with its date,
// where it is, and the stack of permits it needs.
type Event struct {
	// ID is a slug, stable for the life of the event, used in links and in the
	// data file. Name is what the user calls it.
	ID   string `json:"id"`
	Name string `json:"name"`

	City  string `json:"city"`
	Venue string `json:"venue"`
	// Date is the day of the event. Every apply-by date on the board is worked
	// out from it, so changing it moves every deadline at once — nothing is
	// stored that could drift out of step with it.
	Date  Date   `json:"date"`
	Notes string `json:"notes"`

	Permits []Permit `json:"permits"`
}

// PermitTemplate is one entry in a reusable starting list: the shape of a
// permit, with no event-specific dates on it.
type PermitTemplate struct {
	Kind       string    `json:"kind"`
	Label      string    `json:"label"`
	Authority  string    `json:"authority"`
	Link       string    `json:"link"`
	Blocking   bool      `json:"blocking"`
	LeadDays   int       `json:"leadDays"`
	Docs       []DocItem `json:"docs"`
	Note       string    `json:"note"`
	Unverified bool      `json:"unverified"`
	Source     string    `json:"source"`
}

// City is a named, reusable starting list the user can build up — "Pune
// weddings", "Delhi concerts" — so the permit stack for a place is typed once
// and added to each new event there.
type City struct {
	Name      string           `json:"name"`
	Templates []PermitTemplate `json:"templates"`
}

// Settings holds the user's own preferences. The only figure so far is how far
// ahead a permit counts as "due to apply".
type Settings struct {
	DueSoonDays int    `json:"dueSoonDays"`
	Planner     string `json:"planner"`
}

// DefaultSettings is the shipped starting point.
func DefaultSettings() Settings {
	return Settings{DueSoonDays: DefaultDueSoonDays}
}

// Register is the whole data file.
type Register struct {
	// Version tags the data-file shape for a future migration. It is not a
	// hash-chain version — this register is editable, not append-only.
	Version  int      `json:"version"`
	Settings Settings `json:"settings"`
	Cities   []City   `json:"cities"`
	Events   []Event  `json:"events"`
}

const currentVersion = 1

// New starts an empty register with the default settings.
func New() *Register {
	return &Register{
		Version:  currentVersion,
		Settings: DefaultSettings(),
		Cities:   []City{},
		Events:   []Event{},
	}
}

// Normalise repairs a register after it is loaded or copied: it fills in
// defaults, clamps out-of-range figures, trims text and makes sure the slices
// are never nil so the JSON the UI reads is always an array.
func (r *Register) Normalise() {
	if r.Version == 0 {
		r.Version = currentVersion
	}
	if r.Settings.DueSoonDays <= 0 {
		r.Settings.DueSoonDays = DefaultDueSoonDays
	}
	if r.Settings.DueSoonDays > MaxDueSoonDays {
		r.Settings.DueSoonDays = MaxDueSoonDays
	}
	r.Settings.Planner = clip(r.Settings.Planner)
	if r.Cities == nil {
		r.Cities = []City{}
	}
	if r.Events == nil {
		r.Events = []Event{}
	}
	for i := range r.Cities {
		r.Cities[i].Name = clip(r.Cities[i].Name)
		for j := range r.Cities[i].Templates {
			r.Cities[i].Templates[j].normalise()
		}
	}
	for i := range r.Events {
		r.Events[i].normalise()
	}
}

func (e *Event) normalise() {
	e.Name = clip(e.Name)
	e.City = clip(e.City)
	e.Venue = clip(e.Venue)
	e.Notes = clip(e.Notes)
	if e.ID == "" {
		e.ID = slugify(e.Name)
	}
	if e.Permits == nil {
		e.Permits = []Permit{}
	}
	for i := range e.Permits {
		e.Permits[i].normalise()
	}
}

func (p *Permit) normalise() {
	p.Kind = slugify(p.Kind)
	p.Label = clip(p.Label)
	p.Authority = clip(p.Authority)
	p.Link = clip(p.Link)
	p.RefNo = clip(p.RefNo)
	p.Notes = clip(p.Notes)
	p.Source = clip(p.Source)
	if p.LeadDays < 0 {
		p.LeadDays = 0
	}
	if p.LeadDays > MaxLeadDays {
		p.LeadDays = MaxLeadDays
	}
	if s, err := ParseStage(string(p.Stage)); err == nil {
		p.Stage = s
	} else {
		p.Stage = StageTodo
	}
	if p.Docs == nil {
		p.Docs = []DocItem{}
	}
	for i := range p.Docs {
		p.Docs[i].Name = clip(p.Docs[i].Name)
	}
}

func (t *PermitTemplate) normalise() {
	t.Kind = slugify(t.Kind)
	t.Label = clip(t.Label)
	t.Authority = clip(t.Authority)
	t.Link = clip(t.Link)
	t.Note = clip(t.Note)
	t.Source = clip(t.Source)
	if t.LeadDays < 0 {
		t.LeadDays = 0
	}
	if t.LeadDays > MaxLeadDays {
		t.LeadDays = MaxLeadDays
	}
	if t.Docs == nil {
		t.Docs = []DocItem{}
	}
	for i := range t.Docs {
		t.Docs[i].Name = clip(t.Docs[i].Name)
	}
}

// clip trims a free-text field and caps its length, so one pasted document
// cannot bloat the data file.
func clip(s string) string {
	s = strings.TrimSpace(s)
	if len(s) > MaxTextLen {
		s = strings.TrimSpace(s[:MaxTextLen])
	}
	return s
}

// asPermit turns a template into a fresh permit for an event, carrying the
// unverified flag and the source across unchanged.
func (t PermitTemplate) asPermit() Permit {
	docs := make([]DocItem, len(t.Docs))
	for i, d := range t.Docs {
		docs[i] = DocItem{Name: d.Name} // a fresh event starts with nothing ticked
	}
	return Permit{
		Kind:       t.Kind,
		Label:      t.Label,
		Authority:  t.Authority,
		Link:       t.Link,
		Blocking:   t.Blocking,
		LeadDays:   t.LeadDays,
		Stage:      StageTodo,
		Docs:       docs,
		Notes:      t.Note,
		Unverified: t.Unverified,
		Source:     t.Source,
		FromPreset: true,
	}
}
