package events

import (
	"strings"
	"testing"
)

// R3: everything the tool ships about these permits is unverified. Nothing in
// the built-in list may present itself as settled, and no entry may carry an
// invented form number. The one place a national rule is asserted (the Noise
// Rules note) must name a real instrument.
func TestBuiltInsAreAllUnverified(t *testing.T) {
	ts := BuiltInTemplates()
	if len(ts) != 5 {
		t.Fatalf("expected the 5 permits the catalogue names, got %d", len(ts))
	}
	for _, p := range ts {
		if !p.Unverified {
			t.Errorf("%q must be marked unverified", p.Kind)
		}
		if p.LeadDays <= 0 || p.LeadDays > MaxLeadDays {
			t.Errorf("%q lead days %d out of range", p.Kind, p.LeadDays)
		}
		if len(p.Docs) == 0 {
			t.Errorf("%q should carry a document prompt list", p.Kind)
		}
	}
	// The loudspeaker entry is the only one asserting a national rule; it must
	// name the actual instrument, not a guess.
	var loud PermitTemplate
	for _, p := range ts {
		if p.Kind == "loudspeaker-permission" {
			loud = p
		}
	}
	if !strings.Contains(loud.Source, "Noise Pollution (Regulation and Control) Rules, 2000") {
		t.Errorf("loudspeaker source must cite the real rule, got %q", loud.Source)
	}
}

// BuiltInTemplates must return a fresh copy each call so a caller cannot mutate
// the shipped data for everyone else.
func TestBuiltInsAreCopies(t *testing.T) {
	a := BuiltInTemplates()
	a[0].Label = "mutated"
	a[0].Docs[0].Have = true
	b := BuiltInTemplates()
	if b[0].Label == "mutated" || b[0].Docs[0].Have {
		t.Error("BuiltInTemplates must hand back a fresh copy each call")
	}
}
