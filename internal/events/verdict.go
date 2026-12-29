package events

import "fmt"

// Reason is one blocking permit that is not yet secured, and why.
type Reason struct {
	Kind   string `json:"kind"`
	Label  string `json:"label"`
	Detail string `json:"detail"`
}

// Verdict answers the one question a planner asks the night before: as far as
// the permits on THIS EVENT'S LIST go, is every blocking one granted?
//
// It is written so it can never read as more than it is. The answer is always
// scoped to the permits the user has entered. A "clear" verdict does not mean
// the list is complete and does not mean the event is lawful — only that
// nothing on the list is still outstanding. The gap count sits beside it to
// keep the question "is my list complete?" alive, because a required permit
// that was never added is the one way a green board hides an unlawful event.
type Verdict struct {
	EventID   string `json:"eventId"`
	EventName string `json:"eventName"`
	AsOf      Date   `json:"asOf"`

	// Status is one of: clear, blocked, noDate, noBlocking, empty.
	Status   string `json:"status"`
	Colour   string `json:"colour"`
	Headline string `json:"headline"`
	// Scope is the qualifier printed under every verdict, always.
	Scope string `json:"scope"`

	BlockingTotal   int      `json:"blockingTotal"`
	BlockingGranted int      `json:"blockingGranted"`
	Outstanding     []Reason `json:"outstanding"`

	// GapCount is how many built-in starting-list permits are not on this
	// event — a prompt, not a finding.
	GapCount int `json:"gapCount"`
}

const verdictScope = "This checks only the permits on this event's list. It does not know whether your list is complete, and it does not make the event lawful — confirm the full set of permissions with your local fire service, police and excise office."

// VerdictFor builds the verdict for one event as of a day.
func (r *Register) VerdictFor(eventID string, asOf Date) (Verdict, bool) {
	e, _ := r.findEvent(eventID)
	if e == nil {
		return Verdict{}, false
	}
	v := Verdict{
		EventID:     e.ID,
		EventName:   e.Name,
		AsOf:        asOf,
		Scope:       verdictScope,
		Outstanding: []Reason{},
		GapCount:    len(r.Gaps(eventID)),
	}

	for _, p := range e.Permits {
		if !p.Blocking || !p.Stage.CountsForEvent() {
			continue
		}
		v.BlockingTotal++
		if p.Stage.Granted() {
			v.BlockingGranted++
			continue
		}
		row := RowOf(p, e.Date, asOf, r.Settings.DueSoonDays)
		v.Outstanding = append(v.Outstanding, Reason{Kind: p.Kind, Label: p.Label, Detail: row.Label})
	}

	switch {
	case e.Date.Zero():
		v.Status, v.Colour = "noDate", "amber"
		v.Headline = "This event has no date yet — set one so apply-by deadlines can be worked out."
	case len(e.Permits) == 0:
		v.Status, v.Colour = "empty", "amber"
		v.Headline = "Nothing is on this event's list yet. Add the permits it needs from a starting list, then track each one."
	case v.BlockingTotal == 0:
		v.Status, v.Colour = "noBlocking", "amber"
		v.Headline = "No permit on this list is marked as one that would stop the event. If that is wrong, open each permit and mark the ones trading without would be unlawful."
	case len(v.Outstanding) == 0:
		v.Status, v.Colour = "clear", "green"
		v.Headline = fmt.Sprintf("All %s on this event's list are granted.", plural(v.BlockingTotal, "blocking permit", "blocking permits"))
	default:
		v.Status, v.Colour = "blocked", "red"
		v.Headline = fmt.Sprintf("%d of %s on this list %s not yet granted.",
			len(v.Outstanding), plural(v.BlockingTotal, "blocking permit", "blocking permits"), was(len(v.Outstanding)))
	}
	return v, true
}

func was(n int) string {
	if n == 1 {
		return "is"
	}
	return "are"
}
