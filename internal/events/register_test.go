package events

import "testing"

// R5: one permit typed two ways must not become two rows. "Fire NOC" (code
// fire-noc) and a hand-typed "fire noc" collide and are refused as a duplicate;
// a preset add after a hand-typed match is skipped.
func TestLookalikeDedup(t *testing.T) {
	r, id := seedEvent(t)
	if _, err := r.PutPermit(id, Permit{Kind: "fire-noc", Label: "Fire NOC", Blocking: true}); err != nil {
		t.Fatal(err)
	}
	// a second permit named "Fire  N.O.C." with a different code must be refused
	if _, err := r.PutPermit(id, Permit{Label: "Fire  N.O.C."}); err == nil {
		t.Error("a look-alike permit under a new code should be refused, not added twice")
	}
	// adding the built-in fire template must be skipped, not duplicated
	fire := BuiltInTemplates()[0]
	if _, err := r.AddTemplate(id, fire); err == nil {
		t.Error("adding a template that matches an existing permit should be refused")
	}
	e, _ := r.Event(id)
	if len(e.Permits) != 1 {
		t.Errorf("still exactly one permit expected, got %d", len(e.Permits))
	}
	// gaps must treat the hand-typed permit as covering the built-in fire entry
	for _, g := range r.Gaps(id) {
		if g.Kind == "fire-noc" {
			t.Error("fire-noc should not be a gap once a look-alike is on the event")
		}
	}
}

// Editing a permit by re-putting the same code updates it in place.
func TestPutPermitUpdatesInPlace(t *testing.T) {
	r, id := seedEvent(t)
	_, _ = r.PutPermit(id, Permit{Kind: "fire-noc", Label: "Fire NOC", Stage: StageTodo, LeadDays: 30})
	_, _ = r.PutPermit(id, Permit{Kind: "fire-noc", Label: "Fire NOC", Stage: StageGranted, LeadDays: 30})
	e, _ := r.Event(id)
	if len(e.Permits) != 1 || e.Permits[0].Stage != StageGranted {
		t.Errorf("re-putting the same code should update: %d permits, stage %s", len(e.Permits), e.Permits[0].Stage)
	}
}

// R7: changing the event date moves every derived apply-by date; nothing is
// stored that could keep pointing at the old date.
func TestEventDateChangeMovesDeadlines(t *testing.T) {
	r, id := seedEvent(t)
	_, _ = r.PutPermit(id, Permit{Kind: "fire-noc", Label: "Fire NOC", LeadDays: 30, Stage: StageTodo})
	asOf := MustParseDate("2026-11-01")

	before := r.Board(id, asOf)[0].ApplyBy // event 2026-12-25 - 30 = 2026-11-25
	if before.String() != "2026-11-25" {
		t.Fatalf("apply-by before = %s, want 2026-11-25", before)
	}
	// move the event a month later
	if _, err := r.PutEvent(Event{ID: id, Name: "Rao wedding", Date: MustParseDate("2027-01-25")}); err != nil {
		t.Fatal(err)
	}
	after := r.Board(id, asOf)[0].ApplyBy // 2027-01-25 - 30 = 2026-12-26
	if after.String() != "2026-12-26" {
		t.Errorf("apply-by after moving the event = %s, want 2026-12-26", after)
	}
	// editing the event must not have dropped the permit
	if e, _ := r.Event(id); len(e.Permits) != 1 {
		t.Errorf("editing event details dropped permits: %d", len(e.Permits))
	}
}

func TestPutEventRejectsBlankAndBadYear(t *testing.T) {
	r := New()
	if _, err := r.PutEvent(Event{Name: "   "}); err == nil {
		t.Error("a blank name should be refused")
	}
	if _, err := r.PutEvent(Event{Name: "!!!"}); err == nil {
		t.Error("a name with no letters/digits has no id and should be refused")
	}
	if _, err := r.PutEvent(Event{Name: "Gig", Date: NewDate(226, 1, 1)}); err == nil {
		t.Error("a year outside the plausible band should be refused")
	}
}

func TestSetDocBounds(t *testing.T) {
	r, id := seedEvent(t)
	_, _ = r.AddTemplate(id, BuiltInTemplates()[0]) // fire-noc with 5 docs
	if err := r.SetDoc(id, "fire-noc", 0, true); err != nil {
		t.Fatalf("ticking doc 0: %v", err)
	}
	if err := r.SetDoc(id, "fire-noc", 99, true); err == nil {
		t.Error("an out-of-range doc index should be refused")
	}
	e, _ := r.Event(id)
	if !e.Permits[0].Docs[0].Have {
		t.Error("doc 0 should be ticked")
	}
}

func TestAddStartingListAndCity(t *testing.T) {
	r, id := seedEvent(t)
	added, err := r.AddStartingList(id, BuiltInListName)
	if err != nil {
		t.Fatal(err)
	}
	if len(added) != 5 {
		t.Errorf("the built-in list has 5 entries, added %d", len(added))
	}
	// adding again adds nothing (all present)
	again, _ := r.AddStartingList(id, BuiltInListName)
	if len(again) != 0 {
		t.Errorf("re-adding the list should add nothing, added %d", len(again))
	}
	// a saved city list cannot use the built-in name
	if err := r.PutCity(City{Name: BuiltInListName}); err == nil {
		t.Error("saving a city under the reserved built-in name should be refused")
	}
	if err := r.PutCity(City{Name: "Pune weddings", Templates: []PermitTemplate{{Label: "Ground booking", LeadDays: 10}}}); err != nil {
		t.Fatal(err)
	}
	e2, _ := r.PutEvent(Event{Name: "Second wedding", Date: MustParseDate("2027-02-01")})
	add3, err := r.AddStartingList(e2.ID, "Pune weddings")
	if err != nil || len(add3) != 1 {
		t.Errorf("city list should add its one template: %v / %d", err, len(add3))
	}
}
