package events

import (
	"fmt"
	"sort"
)

// Level is the state of one permit on the board as of a given day. It is the
// single place the colour rule is written.
type Level string

const (
	// LevelGranted: issued. The only state that clears a blocking permit.
	LevelGranted Level = "granted"
	// LevelOnTrack: not yet applied, but the apply-by date is comfortably
	// ahead. Not a problem, but not done — kept neutral, not green, so "green"
	// never means anything but granted.
	LevelOnTrack Level = "onTrack"
	// LevelPending: applied and awaiting a decision. NOT cleared: a lodged
	// application is not a permission.
	LevelPending Level = "pending"
	// LevelDueSoon: not yet applied and the apply-by date is near.
	LevelDueSoon Level = "dueSoon"
	// LevelOverdue: not yet applied and the apply-by date has passed.
	LevelOverdue Level = "overdue"
	// LevelRejected: the application was refused.
	LevelRejected Level = "rejected"
	// LevelMissed: the event has already passed and this was never granted.
	LevelMissed Level = "missed"
	// LevelNoDate: the event has no date yet, so no deadline can be worked out.
	LevelNoDate Level = "noDate"
	// LevelSkipped: the user marked this permit not needed for this event.
	LevelSkipped Level = "skipped"
)

// Readiness counts a permit's document checklist.
type Readiness struct {
	Done  int `json:"done"`
	Total int `json:"total"`
}

func readinessOf(p Permit) Readiness {
	r := Readiness{Total: len(p.Docs)}
	for _, d := range p.Docs {
		if d.Have {
			r.Done++
		}
	}
	return r
}

// BoardRow is one permit judged as of one day.
type BoardRow struct {
	Permit      Permit    `json:"permit"`
	ApplyBy     Date      `json:"applyBy"`
	HasApplyBy  bool      `json:"hasApplyBy"`
	DaysToApply int       `json:"daysToApply"`
	DaysToEvent int       `json:"daysToEvent"`
	Level       Level     `json:"level"`
	Colour      string    `json:"colour"`
	Label       string    `json:"label"`
	Ready       Readiness `json:"ready"`
}

// RowOf is the whole status rule for one permit, and the only place it lives.
//
// The apply-by date is worked out here, every time, from the event date and the
// permit's lead time — it is never stored, so moving the event date moves every
// deadline at once and nothing can be left pointing at the old one.
//
// A permit is "due to apply today" on its apply-by date itself (nought days),
// not overdue; it becomes overdue the day after. The one state that means the
// permit is secured is Granted — an application that has been lodged but not
// decided stays Pending, because the office can still refuse it.
func RowOf(p Permit, eventDate, asOf Date, dueSoonDays int) BoardRow {
	row := BoardRow{Permit: p, Ready: readinessOf(p)}
	if !eventDate.Zero() {
		row.ApplyBy = AddDays(eventDate, -p.LeadDays)
		row.HasApplyBy = true
		row.DaysToApply = DaysBetween(asOf, row.ApplyBy)
		row.DaysToEvent = DaysBetween(asOf, eventDate)
	}

	switch p.Stage {
	case StageGranted:
		row.set(LevelGranted, "green", "granted")
		return row
	case StageRejected:
		row.set(LevelRejected, "red", "rejected — this permission was refused")
		return row
	case StageNotNeeded:
		row.set(LevelSkipped, "grey", "marked not needed for this event")
		return row
	}

	// Not granted, not refused, not waived: the application is still in flight.
	if eventDate.Zero() {
		row.set(LevelNoDate, "amber", "no event date yet — set one to get an apply-by date")
		return row
	}
	if eventDate.Before(asOf) {
		row.set(LevelMissed, "red", "the event date has passed and this was never granted")
		return row
	}
	if p.Stage == StageApplied {
		row.set(LevelPending, "amber", "applied — awaiting a decision, not yet granted")
		return row
	}

	// Todo or Preparing: judged by how close the apply-by date is.
	switch d := row.DaysToApply; {
	case d < 0:
		row.set(LevelOverdue, "red", fmt.Sprintf("the apply-by date passed %s ago — apply now and expect to chase it", plural(-d, "day", "days")))
	case d == 0:
		row.set(LevelDueSoon, "amber", "the apply-by date is today")
	case d <= dueSoonDays:
		row.set(LevelDueSoon, "amber", fmt.Sprintf("apply within %s", plural(d, "day", "days")))
	default:
		row.set(LevelOnTrack, "grey", fmt.Sprintf("time in hand — apply by %s (%s)", row.ApplyBy, plural(d, "day", "days")))
	}
	return row
}

func (row *BoardRow) set(level Level, colour, label string) {
	row.Level, row.Colour, row.Label = level, colour, label
}

func plural(n int, one, many string) string {
	if n == 1 {
		return fmt.Sprintf("%d %s", n, one)
	}
	return fmt.Sprintf("%d %s", n, many)
}

// rank orders the board worst first, so the thing most likely to shut the event
// down sits at the top.
func (row BoardRow) rank() int {
	switch row.Level {
	case LevelMissed:
		return 0
	case LevelRejected:
		return 1
	case LevelOverdue:
		return 2
	case LevelDueSoon:
		return 3
	case LevelPending:
		return 4
	case LevelNoDate:
		return 5
	case LevelOnTrack:
		return 6
	case LevelGranted:
		return 7
	case LevelSkipped:
		return 8
	default:
		return 9
	}
}

// Board judges every permit on an event, worst first. A blocking permit sorts
// above a non-blocking one at the same level, because it is the one that can
// stop the day.
func (r *Register) Board(eventID string, asOf Date) []BoardRow {
	e, _ := r.findEvent(eventID)
	if e == nil {
		return nil
	}
	rows := make([]BoardRow, 0, len(e.Permits))
	for _, p := range e.Permits {
		rows = append(rows, RowOf(p, e.Date, asOf, r.Settings.DueSoonDays))
	}
	sort.SliceStable(rows, func(i, j int) bool {
		if rows[i].rank() != rows[j].rank() {
			return rows[i].rank() < rows[j].rank()
		}
		if rows[i].Permit.Blocking != rows[j].Permit.Blocking {
			return rows[i].Permit.Blocking // blocking first
		}
		return rows[i].DaysToEvent < rows[j].DaysToEvent
	})
	return rows
}

// Counts summarises a board by colour for the strip of figures above it.
type Counts struct {
	Red   int `json:"red"`
	Amber int `json:"amber"`
	Green int `json:"green"`
	Grey  int `json:"grey"`
	Total int `json:"total"`
}

// Summarise counts rows by colour.
func Summarise(rows []BoardRow) Counts {
	var c Counts
	for _, row := range rows {
		c.Total++
		switch row.Colour {
		case "red":
			c.Red++
		case "amber":
			c.Amber++
		case "green":
			c.Green++
		default:
			c.Grey++
		}
	}
	return c
}
