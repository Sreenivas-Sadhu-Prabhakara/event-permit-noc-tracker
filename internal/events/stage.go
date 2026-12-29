package events

import (
	"fmt"
	"strings"
	"unicode"
)

// Stage is where one permit has got to. It is asserted by the user from the
// paper in front of them; the tool never guesses it from a date. The one that
// matters is Granted: an application that has been lodged but not yet decided is
// not a permission, and the board never treats Applied as if the event were
// cleared.
type Stage string

const (
	// StageTodo: not started.
	StageTodo Stage = "todo"
	// StagePreparing: gathering documents, not yet lodged.
	StagePreparing Stage = "preparing"
	// StageApplied: lodged with the office, awaiting a decision. NOT a
	// permission.
	StageApplied Stage = "applied"
	// StageGranted: issued. This, and only this, clears a blocking permit.
	StageGranted Stage = "granted"
	// StageRejected: refused. A blocking permit in this stage stops the event
	// loudly.
	StageRejected Stage = "rejected"
	// StageNotNeeded: the user has decided this permit does not apply to this
	// event. It drops out of the verdict entirely, but stays visible so the
	// decision is recorded rather than forgotten.
	StageNotNeeded Stage = "notNeeded"
)

// AllStages lists the stages in the order the interface offers them.
func AllStages() []Stage {
	return []Stage{StageTodo, StagePreparing, StageApplied, StageGranted, StageRejected, StageNotNeeded}
}

// Label is how a stage is written in the interface.
func (s Stage) Label() string {
	switch s {
	case StageTodo:
		return "Not started"
	case StagePreparing:
		return "Preparing"
	case StageApplied:
		return "Applied — awaiting decision"
	case StageGranted:
		return "Granted"
	case StageRejected:
		return "Rejected"
	case StageNotNeeded:
		return "Not needed for this event"
	default:
		return string(s)
	}
}

// ParseStage reads a stage, defaulting a blank one to Todo. An unknown value is
// refused rather than silently kept, so a typo in an import cannot invent a
// stage the board does not understand.
func ParseStage(raw string) (Stage, error) {
	switch Stage(strings.TrimSpace(raw)) {
	case "", StageTodo:
		return StageTodo, nil
	case StagePreparing:
		return StagePreparing, nil
	case StageApplied:
		return StageApplied, nil
	case StageGranted:
		return StageGranted, nil
	case StageRejected:
		return StageRejected, nil
	case StageNotNeeded:
		return StageNotNeeded, nil
	default:
		return "", fmt.Errorf("%q is not a stage this tool knows", raw)
	}
}

// Granted is the single question the verdict turns on.
func (s Stage) Granted() bool { return s == StageGranted }

// Counts towards the verdict: a "not needed" permit is excluded from the count
// of what the event requires.
func (s Stage) CountsForEvent() bool { return s != StageNotNeeded }

// normKey folds a label or a short code to a comparison key: lower case, with
// every space and punctuation mark removed. It is what stops "Fire NOC",
// "fire-noc" and "Fire  N.O.C." from being treated as three different permits,
// which once made a clash checker report "no clash" when there plainly was one.
func normKey(s string) string {
	var b strings.Builder
	for _, r := range s {
		if unicode.IsLetter(r) || unicode.IsDigit(r) {
			b.WriteRune(unicode.ToLower(r))
		}
	}
	return b.String()
}

// slugify turns a label into a short code: lower case, words joined by hyphens,
// everything else dropped. An empty result is reported so the caller can refuse
// it rather than store a permit with no code.
func slugify(s string) string {
	var parts []string
	var cur strings.Builder
	for _, r := range s {
		if unicode.IsLetter(r) || unicode.IsDigit(r) {
			cur.WriteRune(unicode.ToLower(r))
			continue
		}
		if cur.Len() > 0 {
			parts = append(parts, cur.String())
			cur.Reset()
		}
	}
	if cur.Len() > 0 {
		parts = append(parts, cur.String())
	}
	return strings.Join(parts, "-")
}
