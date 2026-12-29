package events

// The one built-in starting list.
//
// It is a prompt, not an authority. The five entries are the permissions the
// catalogue entry names for a large event in India — fire, police, loudspeaker,
// temporary liquor and the safety of any temporary structure. WHETHER each
// applies, WHICH office issues it, HOW LONG it takes and WHAT DOCUMENTS it needs
// are set by a state, a city, a police commissionerate or an excise office, and
// they differ from place to place and change over time. So every entry is
// marked unverified, every lead time is a conservative convention the user must
// confirm, and no form number is invented. Where a national rule can be stated
// with confidence it is put in Source as a note; it drives no calculation.
//
// The user confirms each entry against the office named, deletes the ones that
// do not apply, adds the ones this list has never heard of, and saves their own
// per-city lists once they know a place.

// BuiltInListName is the name shown for the built-in list, and the name
// reserved so a saved city list cannot shadow it.
const BuiltInListName = "Typical Indian event permits (confirm locally)"

const confirmNote = "This is a starting prompt, not a confirmed requirement. Confirm whether it applies, the issuing office, the processing time and the documents with the office named before you rely on it."

// BuiltInTemplates returns a fresh copy of the built-in starting list each call,
// so a caller can never mutate the shipped data.
func BuiltInTemplates() []PermitTemplate {
	return []PermitTemplate{
		{
			Kind:       "fire-noc",
			Label:      "Fire NOC / fire-safety clearance",
			Authority:  "Local fire service (State Fire & Emergency Services / municipal fire department)",
			Blocking:   true,
			LeadDays:   30,
			Unverified: true,
			Note:       "Large gatherings and any temporary stage, tent or pandal commonly need a fire-safety sign-off. " + confirmNote,
			Docs: []DocItem{
				{Name: "Venue floor plan with exits and gangways marked"},
				{Name: "Expected number of guests / occupancy"},
				{Name: "Firefighting arrangements (extinguishers, water, trained staff)"},
				{Name: "Electrical-safety / DG-set details"},
				{Name: "Details of any temporary structure, stage or tent"},
			},
		},
		{
			Kind:       "police-permission",
			Label:      "Police permission / event NOC",
			Authority:  "Local police station or Police Commissionerate",
			Blocking:   true,
			LeadDays:   21,
			Unverified: true,
			Note:       "A permission for crowd control and public order, usually filed at the local police station or with the Commissioner/DCP. " + confirmNote,
			Docs: []DocItem{
				{Name: "Event details: date, timings, programme"},
				{Name: "Expected number of guests"},
				{Name: "Security and parking arrangements"},
				{Name: "Venue owner's consent / booking proof"},
				{Name: "Organiser's identity and contact"},
			},
		},
		{
			Kind:       "loudspeaker-permission",
			Label:      "Loudspeaker / public-address permission",
			Authority:  "Authority designated under the Noise Pollution Rules (commonly the local police)",
			Blocking:   true,
			LeadDays:   15,
			Unverified: true,
			Source:     "Noise Pollution (Regulation and Control) Rules, 2000, rule 5: a loudspeaker or PA system needs written permission; it may not be used between 10 p.m. and 6 a.m. except in closed premises (auditoria, banquet halls, etc.); a State Government may, by the 2002 amendment, permit use between 10 p.m. and midnight on a limited number of occasions. The rule is national; the permission process and any local relaxation are set locally.",
			Note:       "Using amplified sound at an event needs written permission, and night-time use is restricted by the national rule in Source. Confirm the permitted hours and the application process with your local authority. " + confirmNote,
			Docs: []DocItem{
				{Name: "Venue and date of use"},
				{Name: "Hours the PA / loudspeakers will run"},
				{Name: "Consent of the venue / premises"},
			},
		},
		{
			Kind:       "temporary-liquor-licence",
			Label:      "Temporary liquor licence (if alcohol is served)",
			Authority:  "State Excise Department",
			Blocking:   true,
			LeadDays:   21,
			Unverified: true,
			Source:     "State-specific. For example, the Delhi Excise Department requires a temporary licence (the P-10) to serve liquor at a private function; other states have their own temporary-licence forms and fees. A venue booking does not by itself permit serving alcohol.",
			Note:       "Needed only if alcohol will be served. The form, fee and processing time are set by your State Excise and differ by state. " + confirmNote,
			Docs: []DocItem{
				{Name: "Event details and venue booking proof"},
				{Name: "Applicant's identity proof"},
				{Name: "Fee payment / challan"},
				{Name: "Venue owner's no-objection, where asked"},
			},
		},
		{
			Kind:       "temporary-structure-safety",
			Label:      "Temporary structure safety (pandal / stage / tent)",
			Authority:  "Municipal corporation or local body (and a licensed structural engineer)",
			Blocking:   true,
			LeadDays:   21,
			Unverified: true,
			Note:       "Where a pandal, stage, seating structure or large tent is erected, a stability certificate from a licensed engineer and a local-body sign-off are commonly required. " + confirmNote,
			Docs: []DocItem{
				{Name: "Structural stability certificate from a licensed engineer"},
				{Name: "Layout and dimensions of the structure"},
				{Name: "Fire-safety arrangements for the structure"},
				{Name: "Electrical-safety arrangements"},
			},
		},
	}
}
