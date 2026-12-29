package events

import (
	"strings"
	"testing"
)

func seedEvent(t *testing.T) (*Register, string) {
	t.Helper()
	r := New()
	e, err := r.PutEvent(Event{Name: "Rao wedding", City: "Pune", Date: MustParseDate("2026-12-25")})
	if err != nil {
		t.Fatalf("PutEvent: %v", err)
	}
	return r, e.ID
}

// R4: a blocking permit that has only been APPLIED for does not clear the event.
func TestVerdictAppliedIsNotGranted(t *testing.T) {
	r, id := seedEvent(t)
	if _, err := r.PutPermit(id, Permit{Kind: "fire-noc", Label: "Fire NOC", Blocking: true, Stage: StageApplied, LeadDays: 30}); err != nil {
		t.Fatal(err)
	}
	v, _ := r.VerdictFor(id, MustParseDate("2026-12-01"))
	if v.Status != "blocked" {
		t.Fatalf("applied-only blocking permit should block, got %q", v.Status)
	}
	if len(v.Outstanding) != 1 || v.Outstanding[0].Kind != "fire-noc" {
		t.Fatalf("the applied permit should be listed as outstanding, got %+v", v.Outstanding)
	}

	// granting it clears the event
	if _, err := r.PutPermit(id, Permit{Kind: "fire-noc", Label: "Fire NOC", Blocking: true, Stage: StageGranted, LeadDays: 30}); err != nil {
		t.Fatal(err)
	}
	v, _ = r.VerdictFor(id, MustParseDate("2026-12-01"))
	if v.Status != "clear" || v.BlockingGranted != 1 {
		t.Fatalf("granting should clear: status=%q granted=%d", v.Status, v.BlockingGranted)
	}
}

// R1: a "clear" verdict must stay scoped to the listed permits and must flag
// that built-in permits are still not on the event — it must never read as an
// unqualified "you are compliant".
func TestVerdictClearIsScopedAndFlagsGaps(t *testing.T) {
	r, id := seedEvent(t)
	// Add just ONE blocking permit and grant it. The other four built-ins are gaps.
	if _, err := r.PutPermit(id, Permit{Kind: "fire-noc", Label: "Fire NOC", Blocking: true, Stage: StageGranted, LeadDays: 30}); err != nil {
		t.Fatal(err)
	}
	v, _ := r.VerdictFor(id, MustParseDate("2026-12-01"))
	if v.Status != "clear" {
		t.Fatalf("one granted blocking permit, no others: expected clear, got %q", v.Status)
	}
	if v.GapCount != 4 {
		t.Errorf("four built-in permits are not on the event, GapCount = %d, want 4", v.GapCount)
	}
	if v.Scope == "" {
		t.Error("every verdict must carry the scope qualifier")
	}
	// The headline must not claim lawfulness/compliance in absolute terms.
	low := strings.ToLower(v.Headline + " " + v.Scope)
	if !strings.Contains(strings.ToLower(v.Headline), "on this event's list") {
		t.Errorf("clear headline must be scoped to the list: %q", v.Headline)
	}
	for _, banned := range []string{"you are compliant", "fully compliant", "legally cleared", "all permits obtained"} {
		if strings.Contains(low, banned) {
			t.Errorf("verdict must not claim %q: %q / %q", banned, v.Headline, v.Scope)
		}
	}
}

// An event with only non-blocking permits must not read as ready.
func TestVerdictNoBlockingIsNotReady(t *testing.T) {
	r, id := seedEvent(t)
	if _, err := r.PutPermit(id, Permit{Kind: "parking", Label: "Parking note", Blocking: false, Stage: StageGranted}); err != nil {
		t.Fatal(err)
	}
	v, _ := r.VerdictFor(id, MustParseDate("2026-12-01"))
	if v.Status != "noBlocking" {
		t.Errorf("no blocking permit marked: expected noBlocking, got %q", v.Status)
	}
}

func TestVerdictEmptyAndNoDate(t *testing.T) {
	r, id := seedEvent(t)
	v, _ := r.VerdictFor(id, MustParseDate("2026-12-01"))
	if v.Status != "empty" {
		t.Errorf("no permits yet: expected empty, got %q", v.Status)
	}

	r2 := New()
	e, _ := r2.PutEvent(Event{Name: "Undated gig"}) // no date
	_, _ = r2.PutPermit(e.ID, Permit{Kind: "fire-noc", Label: "Fire NOC", Blocking: true, Stage: StageTodo})
	v2, _ := r2.VerdictFor(e.ID, MustParseDate("2026-12-01"))
	if v2.Status != "noDate" {
		t.Errorf("event with no date: expected noDate, got %q", v2.Status)
	}
}

// A permit marked "not needed" is excluded from what the event requires.
func TestVerdictNotNeededExcluded(t *testing.T) {
	r, id := seedEvent(t)
	_, _ = r.PutPermit(id, Permit{Kind: "fire-noc", Label: "Fire NOC", Blocking: true, Stage: StageGranted, LeadDays: 30})
	_, _ = r.PutPermit(id, Permit{Kind: "temporary-liquor-licence", Label: "Liquor", Blocking: true, Stage: StageNotNeeded})
	v, _ := r.VerdictFor(id, MustParseDate("2026-12-01"))
	if v.BlockingTotal != 1 || v.Status != "clear" {
		t.Errorf("a not-needed permit must not count: total=%d status=%q", v.BlockingTotal, v.Status)
	}
}
