package events

import (
	"fmt"
	"sort"
)

// validateDate rejects a date whose year is outside the plausible band, so a
// slipped digit (an event in the year 226, or 20226) shows up as an error
// rather than as a nonsensical deadline.
func validateDate(d Date, what string) error {
	if d.Zero() {
		return nil
	}
	if d.Year < earliestYear || d.Year > latestYear {
		return fmt.Errorf("the %s year %d is outside %d–%d — check the date", what, d.Year, earliestYear, latestYear)
	}
	return nil
}

// findEvent returns a pointer to the event with the given id and its index, or
// (nil, -1) if there is none. The id is matched on its normalised key so a
// trailing space or a case change in a URL cannot miss it.
func (r *Register) findEvent(id string) (*Event, int) {
	key := normKey(id)
	for i := range r.Events {
		if normKey(r.Events[i].ID) == key {
			return &r.Events[i], i
		}
	}
	return nil, -1
}

// Event returns a copy of one event, for a reader that must not hold a pointer
// into the register.
func (r *Register) Event(id string) (Event, bool) {
	e, _ := r.findEvent(id)
	if e == nil {
		return Event{}, false
	}
	return *e, true
}

// PutEvent creates an event or updates the details of an existing one. Updating
// never touches the event's permits — only its name, city, venue, date and
// notes — because those are a different kind of change and losing a permit
// stack to a typo in the name would be unforgivable.
func (r *Register) PutEvent(in Event) (Event, error) {
	in.normalise()
	if in.Name == "" {
		return Event{}, fmt.Errorf("an event needs a name")
	}
	if err := validateDate(in.Date, "event"); err != nil {
		return Event{}, err
	}

	// An explicit id (an edit) is honoured; otherwise the id is the slug of the
	// name, and a blank slug (a name with no letters or digits) is refused.
	id := in.ID
	if id == "" {
		id = slugify(in.Name)
	}
	if id == "" {
		return Event{}, fmt.Errorf("that event name has no letters or digits to make an id from")
	}

	if existing, _ := r.findEvent(id); existing != nil {
		existing.Name = in.Name
		existing.City = in.City
		existing.Venue = in.Venue
		existing.Date = in.Date
		existing.Notes = in.Notes
		return *existing, nil
	}

	if len(r.Events) >= MaxEvents {
		return Event{}, fmt.Errorf("this tool holds at most %d events", MaxEvents)
	}
	in.ID = id
	if in.Permits == nil {
		in.Permits = []Permit{}
	}
	r.Events = append(r.Events, in)
	return in, nil
}

// RemoveEvent deletes an event and all its permits. It reports whether there
// was one to remove.
func (r *Register) RemoveEvent(id string) bool {
	_, idx := r.findEvent(id)
	if idx < 0 {
		return false
	}
	r.Events = append(r.Events[:idx], r.Events[idx+1:]...)
	return true
}

// findPermit returns a pointer to a permit within an event, matched on the
// normalised key of its kind, and its index.
func (e *Event) findPermit(kind string) (*Permit, int) {
	key := normKey(kind)
	if key == "" {
		return nil, -1
	}
	for i := range e.Permits {
		if normKey(e.Permits[i].Kind) == key {
			return &e.Permits[i], i
		}
	}
	return nil, -1
}

// hasLookalike reports whether the event already holds a permit whose kind or
// label normalises to the same key as the candidate's — the check that stops
// "Fire NOC" and "fire-noc" becoming two rows that each think the other is
// missing.
func (e *Event) hasLookalike(kind, label string) (string, bool) {
	wantK, wantL := normKey(kind), normKey(label)
	for i := range e.Permits {
		k, l := normKey(e.Permits[i].Kind), normKey(e.Permits[i].Label)
		if (wantK != "" && (wantK == k || wantK == l)) || (wantL != "" && (wantL == k || wantL == l)) {
			return e.Permits[i].Kind, true
		}
	}
	return "", false
}

// PutPermit adds a permit to an event or updates one already there, keyed on
// the normalised kind. A blank kind is derived from the label, so a user who
// types only "Fire NOC" gets the code "fire-noc".
func (r *Register) PutPermit(eventID string, in Permit) (Permit, error) {
	e, _ := r.findEvent(eventID)
	if e == nil {
		return Permit{}, fmt.Errorf("no event with id %q", eventID)
	}
	in.normalise()
	// Whether the caller gave a code tells an edit (code supplied, update that
	// row) apart from an add (only a name typed, derive a code). It matters when
	// the derived code collides with an existing one: an edit updates it, an add
	// must be refused rather than silently clobber a different permit.
	hadKind := in.Kind != ""
	if in.Kind == "" {
		in.Kind = slugify(in.Label)
	}
	if in.Kind == "" {
		return Permit{}, fmt.Errorf("a permit needs a short code or a name")
	}
	if in.Label == "" {
		in.Label = in.Kind
	}
	if err := validateDate(in.AppliedOn, "applied-on"); err != nil {
		return Permit{}, err
	}
	if err := validateDate(in.DecidedOn, "decided-on"); err != nil {
		return Permit{}, err
	}

	if existing, idx := e.findPermit(in.Kind); existing != nil {
		if !hadKind {
			return Permit{}, fmt.Errorf("this event already has a permit like that (%q) — edit it instead of adding a second", existing.Kind)
		}
		in.Kind = existing.Kind // keep the stored code spelling
		e.Permits[idx] = in
		return in, nil
	}

	// A new permit whose name clashes with an existing one under a different
	// code is refused: two rows for one permission is how a board comes to say
	// everything is in hand when one copy is still outstanding.
	if clash, ok := e.hasLookalike(in.Kind, in.Label); ok {
		return Permit{}, fmt.Errorf("this event already has a permit like that (%q) — edit it instead of adding a second", clash)
	}
	if len(e.Permits) >= MaxPermitsPerEvent {
		return Permit{}, fmt.Errorf("one event holds at most %d permits", MaxPermitsPerEvent)
	}
	e.Permits = append(e.Permits, in)
	return in, nil
}

// RemovePermit deletes one permit from an event.
func (r *Register) RemovePermit(eventID, kind string) bool {
	e, _ := r.findEvent(eventID)
	if e == nil {
		return false
	}
	_, idx := e.findPermit(kind)
	if idx < 0 {
		return false
	}
	e.Permits = append(e.Permits[:idx], e.Permits[idx+1:]...)
	return true
}

// AddTemplate puts one starting-list entry onto an event, unless an equivalent
// permit is already there. It returns the permit added.
func (r *Register) AddTemplate(eventID string, t PermitTemplate) (Permit, error) {
	e, _ := r.findEvent(eventID)
	if e == nil {
		return Permit{}, fmt.Errorf("no event with id %q", eventID)
	}
	t.normalise()
	if t.Kind == "" {
		t.Kind = slugify(t.Label)
	}
	if t.Kind == "" {
		return Permit{}, fmt.Errorf("that starting-list entry has no code or name")
	}
	if _, ok := e.hasLookalike(t.Kind, t.Label); ok {
		return Permit{}, fmt.Errorf("%q is already on this event", t.Label)
	}
	if len(e.Permits) >= MaxPermitsPerEvent {
		return Permit{}, fmt.Errorf("one event holds at most %d permits", MaxPermitsPerEvent)
	}
	p := t.asPermit()
	e.Permits = append(e.Permits, p)
	return p, nil
}

// AddStartingList puts every entry of a named starting list onto an event,
// skipping the ones already there. A built-in list name is resolved first, then
// a city the user has saved.
func (r *Register) AddStartingList(eventID, listName string) ([]Permit, error) {
	e, _ := r.findEvent(eventID)
	if e == nil {
		return nil, fmt.Errorf("no event with id %q", eventID)
	}
	templates, ok := r.startingList(listName)
	if !ok {
		return nil, fmt.Errorf("no starting list called %q", listName)
	}
	added := []Permit{}
	for _, t := range templates {
		p, err := r.AddTemplate(eventID, t)
		if err != nil {
			continue // already present, or the event is full — skip quietly
		}
		added = append(added, p)
	}
	return added, nil
}

// startingList resolves a list name to its templates: the one built-in list, or
// a city the user has saved.
func (r *Register) startingList(name string) ([]PermitTemplate, bool) {
	key := normKey(name)
	if key == normKey(BuiltInListName) {
		return BuiltInTemplates(), true
	}
	for i := range r.Cities {
		if normKey(r.Cities[i].Name) == key {
			return r.Cities[i].Templates, true
		}
	}
	return nil, false
}

// SetDoc ticks or unticks one document on one permit's checklist.
func (r *Register) SetDoc(eventID, kind string, index int, have bool) error {
	e, _ := r.findEvent(eventID)
	if e == nil {
		return fmt.Errorf("no event with id %q", eventID)
	}
	p, _ := e.findPermit(kind)
	if p == nil {
		return fmt.Errorf("no permit %q on that event", kind)
	}
	if index < 0 || index >= len(p.Docs) {
		return fmt.Errorf("there is no document %d on that permit", index)
	}
	p.Docs[index].Have = have
	return nil
}

// PutCity saves a reusable city starting list. It replaces one of the same
// name. The built-in list name is reserved so a saved list cannot shadow it.
func (r *Register) PutCity(in City) error {
	in.Name = clip(in.Name)
	if in.Name == "" {
		return fmt.Errorf("a saved list needs a name")
	}
	if normKey(in.Name) == normKey(BuiltInListName) {
		return fmt.Errorf("%q is the built-in list's name — choose another", in.Name)
	}
	for i := range in.Templates {
		in.Templates[i].normalise()
		if in.Templates[i].Kind == "" {
			in.Templates[i].Kind = slugify(in.Templates[i].Label)
		}
	}
	for i := range r.Cities {
		if normKey(r.Cities[i].Name) == normKey(in.Name) {
			r.Cities[i] = in
			return nil
		}
	}
	r.Cities = append(r.Cities, in)
	return nil
}

// Gaps lists the built-in templates whose permit is not on the event — a prompt
// to decide whether each applies, never a finding that the event is unlawful.
// It is matched on the look-alike key so a permit the user typed by hand still
// counts as present.
func (r *Register) Gaps(eventID string) []PermitTemplate {
	e, _ := r.findEvent(eventID)
	if e == nil {
		return nil
	}
	out := []PermitTemplate{}
	for _, t := range BuiltInTemplates() {
		if _, ok := e.hasLookalike(t.Kind, t.Label); !ok {
			out = append(out, t)
		}
	}
	return out
}

// SortedEvents returns the events ordered soonest first, with dateless events
// last, for the interface's event list.
func (r *Register) SortedEvents() []Event {
	out := make([]Event, len(r.Events))
	copy(out, r.Events)
	sort.SliceStable(out, func(i, j int) bool {
		a, b := out[i].Date, out[j].Date
		if a.Zero() != b.Zero() {
			return !a.Zero() // a real date sorts before a missing one
		}
		if a.Equal(b) {
			return out[i].Name < out[j].Name
		}
		return a.Before(b)
	})
	return out
}
