package events

import (
	"testing"
	"time"
)

func TestParseDateRejectsImpossible(t *testing.T) {
	for _, bad := range []string{"2027-02-29", "2026-13-01", "2026-00-10", "01-02-2026", "2026/02/01", "not a date"} {
		if _, err := ParseDate(bad); err == nil {
			t.Errorf("ParseDate(%q) should have failed", bad)
		}
	}
	if _, err := ParseDate("2028-02-29"); err != nil {
		t.Errorf("2028 is a leap year, 29 Feb is real: %v", err)
	}
	d, err := ParseDate("")
	if err != nil || !d.Zero() {
		t.Errorf("empty date should parse to the zero date without error, got %v %v", d, err)
	}
}

// R2: apply-by arithmetic must be exact across month ends and a leap-year
// February, and "days between" must be symmetric and signed.
func TestAddDaysAndBetween(t *testing.T) {
	cases := []struct {
		from string
		days int
		want string
	}{
		{"2026-03-01", -1, "2026-02-28"},
		{"2028-03-01", -1, "2028-02-29"},  // leap year
		{"2027-01-10", -21, "2026-12-20"}, // crosses the year
		{"2026-12-25", -30, "2026-11-25"},
		{"2026-06-15", 0, "2026-06-15"},
	}
	for _, c := range cases {
		got := AddDays(MustParseDate(c.from), c.days)
		if got.String() != c.want {
			t.Errorf("AddDays(%s, %d) = %s, want %s", c.from, c.days, got, c.want)
		}
	}

	a, b := MustParseDate("2026-12-01"), MustParseDate("2026-12-25")
	if DaysBetween(a, b) != 24 {
		t.Errorf("DaysBetween forward = %d, want 24", DaysBetween(a, b))
	}
	if DaysBetween(b, a) != -24 {
		t.Errorf("DaysBetween backward = %d, want -24", DaysBetween(b, a))
	}
	if DaysBetween(a, a) != 0 {
		t.Errorf("same day should be 0 days")
	}
	// exact across a leap day
	if n := DaysBetween(MustParseDate("2028-02-28"), MustParseDate("2028-03-01")); n != 2 {
		t.Errorf("28 Feb to 1 Mar in a leap year is 2 days, got %d", n)
	}
}

func TestTodayIsFresh(t *testing.T) {
	// Today must reflect the wall clock, not a cached value — a page open
	// overnight must not keep answering with yesterday.
	now := time.Now()
	today := Today()
	if today.Year != now.Year() || today.Month != now.Month() || today.Day != now.Day() {
		t.Errorf("Today() = %s, wall clock = %04d-%02d-%02d", today, now.Year(), now.Month(), now.Day())
	}
}
