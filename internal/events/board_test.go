package events

import "testing"

// R2 + R4: the level derivation is the heart of the tool. One table drives the
// apply-by boundary (today, overdue, due-soon, on-track), the "applied is not
// granted" rule, rejection, a passed event, and a missing date.
func TestRowOfLevels(t *testing.T) {
	event := MustParseDate("2026-12-25")
	today := MustParseDate("2026-12-01") // 24 days before the event
	dueSoon := 14

	cases := []struct {
		name       string
		lead       int
		stage      Stage
		wantLevel  Level
		wantColour string
	}{
		// granted clears, whatever the dates say
		{"granted is green", 30, StageGranted, LevelGranted, "green"},
		// applied is NOT cleared, even with time in hand
		{"applied stays amber pending", 5, StageApplied, LevelPending, "amber"},
		// rejected is loud red
		{"rejected is red", 5, StageRejected, LevelRejected, "red"},
		// not needed drops out, grey
		{"not needed is grey", 5, StageNotNeeded, LevelSkipped, "grey"},
		// lead 5 -> apply-by 2026-12-20, 19 days ahead -> on track
		{"comfortable apply-by is on track (grey, not green)", 5, StageTodo, LevelOnTrack, "grey"},
		// lead 20 -> apply-by 2026-12-05, 4 days ahead -> due soon
		{"apply-by within the window is amber", 20, StageTodo, LevelDueSoon, "amber"},
		// lead 24 -> apply-by == today -> due soon, NOT overdue
		{"apply-by today is due soon not overdue", 24, StagePreparing, LevelDueSoon, "amber"},
		// lead 30 -> apply-by 2026-11-25, 6 days past -> overdue
		{"apply-by passed is overdue red", 30, StageTodo, LevelOverdue, "red"},
	}
	for _, c := range cases {
		p := Permit{Kind: "x", Label: "X", LeadDays: c.lead, Stage: c.stage}
		row := RowOf(p, event, today, dueSoon)
		if row.Level != c.wantLevel || row.Colour != c.wantColour {
			t.Errorf("%s: got level=%s colour=%s, want level=%s colour=%s (label %q)",
				c.name, row.Level, row.Colour, c.wantLevel, c.wantColour, row.Label)
		}
	}
}

func TestRowOfApplyByDerivation(t *testing.T) {
	// R2/R7: apply-by is derived, never stored. lead 21, event 2027-01-10.
	p := Permit{Kind: "fire", LeadDays: 21, Stage: StageTodo}
	row := RowOf(p, MustParseDate("2027-01-10"), MustParseDate("2026-12-01"), 14)
	if row.ApplyBy.String() != "2026-12-20" {
		t.Fatalf("apply-by = %s, want 2026-12-20", row.ApplyBy)
	}
	if row.DaysToApply != 19 {
		t.Errorf("days to apply = %d, want 19", row.DaysToApply)
	}
	if row.DaysToEvent != 40 {
		t.Errorf("days to event = %d, want 40", row.DaysToEvent)
	}
}

func TestRowOfNoDate(t *testing.T) {
	p := Permit{Kind: "fire", LeadDays: 21, Stage: StageTodo}
	row := RowOf(p, Date{}, MustParseDate("2026-12-01"), 14)
	if row.Level != LevelNoDate || row.HasApplyBy {
		t.Errorf("an event with no date gives no apply-by: level=%s hasApplyBy=%v", row.Level, row.HasApplyBy)
	}
}

// R11: a passed event with an ungranted blocking permit must surface loudly, not
// read as quietly fine.
func TestRowOfPassedEvent(t *testing.T) {
	today := MustParseDate("2026-12-26")
	event := MustParseDate("2026-12-25") // yesterday
	if row := RowOf(Permit{Kind: "fire", Stage: StageTodo}, event, today, 14); row.Level != LevelMissed || row.Colour != "red" {
		t.Errorf("passed + ungranted should be missed/red, got %s/%s", row.Level, row.Colour)
	}
	// but a granted permit for a past event is still green, not alarming
	if row := RowOf(Permit{Kind: "fire", Stage: StageGranted}, event, today, 14); row.Level != LevelGranted {
		t.Errorf("passed + granted should stay granted, got %s", row.Level)
	}
}
