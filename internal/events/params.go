package events

// Every figure this tool ships lives in this file, is labelled indicative, and
// can be overridden inside the tool. Nothing here is a published table. Whether
// a permit is needed, how long an office takes, and what documents it wants are
// all set by a state, a city, a police commissionerate or an excise office, and
// they are revised. The arithmetic always follows the figure the user has set;
// the shipped number is only a starting point so an empty event is not useless.

// ---------- "apply soon" reminder window ----------
//
// The board flags a permit as due to apply when its apply-by date is this many
// days away or nearer. This is the tool's own convention, not anyone's service
// standard, and the user sets their own under Settings.
const DefaultDueSoonDays = 14

// MaxDueSoonDays caps the reminder window so a mistyped figure cannot paint the
// whole board amber.
const MaxDueSoonDays = 3650

// ---------- processing lead times ----------
//
// DefaultLeadDays is how long the tool assumes, absent anything better, that a
// permit takes to come through once applied for — used to work an apply-by date
// backwards from the event. It is a convention; the real answer depends on the
// office, the queue and the season. Every preset carries its own lead time and
// every one is editable.
const DefaultLeadDays = 21

// MaxLeadDays caps a lead time at two years, far beyond anything plausible, so a
// typo cannot push an apply-by date into the last decade.
const MaxLeadDays = 730

// ---------- sanity caps ----------
const (
	// MaxTextLen caps every free-text field the user types, so a pasted
	// document cannot bloat the data file.
	MaxTextLen = 500
	// MaxEvents and MaxPermitsPerEvent bound the register so a broken import
	// cannot fill the disk. A planner tracks a handful of live events, each
	// with a handful of permits.
	MaxEvents          = 2000
	MaxPermitsPerEvent = 60
	// MaxDocsPerPermit caps one permit's document checklist.
	MaxDocsPerPermit = 60
	// earliestYear and latestYear bound a date the user types, so a slipped
	// digit shows up as an error, not a deadline in the year 226.
	earliestYear = 1900
	latestYear   = 2200
)
