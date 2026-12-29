package events

import (
	"encoding/csv"
	"fmt"
	"io"
	"strconv"
)

// WriteBoardCSV writes one event's board as a plain CSV, one row per permit.
//
// This is the tool's OWN working layout for carrying the board to an office or
// a spreadsheet — it is not a prescribed form and must not be filed as one.
// Backing up the whole register is done by copying the JSON data file, not this.
func (r *Register) WriteBoardCSV(w io.Writer, eventID string, asOf Date) error {
	e, _ := r.findEvent(eventID)
	if e == nil {
		return fmt.Errorf("no event with id %q", eventID)
	}
	rows := r.Board(eventID, asOf)

	cw := csv.NewWriter(w)
	_ = cw.Write([]string{
		"event", "city", "venue", "event_date", "as_of",
		"permit", "authority", "blocking", "lead_days", "apply_by",
		"days_to_apply", "days_to_event", "stage", "status", "unverified",
		"docs_done", "docs_total", "ref_no", "link", "source",
	})
	for _, row := range rows {
		p := row.Permit
		applyBy, daysApply, daysEvent := "", "", ""
		if row.HasApplyBy {
			applyBy = row.ApplyBy.String()
			daysApply = strconv.Itoa(row.DaysToApply)
			daysEvent = strconv.Itoa(row.DaysToEvent)
		}
		_ = cw.Write([]string{
			e.Name, e.City, e.Venue, e.Date.String(), asOf.String(),
			p.Label, p.Authority, yesNo(p.Blocking), strconv.Itoa(p.LeadDays), applyBy,
			daysApply, daysEvent, p.Stage.Label(), row.Label, yesNo(p.Unverified),
			strconv.Itoa(row.Ready.Done), strconv.Itoa(row.Ready.Total), p.RefNo, p.Link, p.Source,
		})
	}
	cw.Flush()
	return cw.Error()
}

func yesNo(b bool) string {
	if b {
		return "yes"
	}
	return "no"
}
