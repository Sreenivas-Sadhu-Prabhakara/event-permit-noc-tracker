# Event Permit & NOC Tracker

Part of **Open MSME** — free, open, offline tools for micro and small businesses.

A local tool that tracks every permit and no-objection certificate a large event
needs — fire NOC, police permission, a loudspeaker permit, a temporary liquor
licence, sign-off on a temporary structure — works each *apply-by* deadline
backwards from the event date, and shows at a glance what is still outstanding.
One missing permit can stop an event on the day; this keeps them in one place.

## What it does

- **One status board per event.** Each event has its own date, city, venue and
  permit list. Every apply-by date is derived from the event date, so moving the
  date moves every deadline at once.
- **Apply-by, not just the event date.** Give a permit a lead time and the board
  shows the date you must apply by, whether it has passed (red), is near (amber)
  or is comfortably ahead, and how many days remain.
- **"Applied" is never treated as "granted."** A lodged application is not a
  permission. Only a permit you mark *granted* clears the event's verdict; one
  that is merely applied for stays amber until the office decides.
- **A scoped verdict.** "All blocking permits on this event's list are granted" —
  never "you are compliant". It also counts the starting-list permits you have
  *not* added, so a short list cannot read as a complete one.
- **Document checklists** per permit, a CSV export of the board, and a print view.
- **Offline.** Everything is one JSON file on your machine. No accounts, no
  uploads, no outbound network calls of any kind.

## Who it's for

Event managers, banquet venues and wedding planners in India who juggle several
permits across several offices for each event.

## The rules it implements

This tool ships **no** statutory rate, deadline or form as settled fact, because
whether a permit is needed, which office issues it, how long it takes and what it
costs are set by your **state and city** and they change. The built-in starting
list is a *prompt*: every entry is marked **unverified**, every lead time is a
conservative default you must confirm, and no form number is invented. The one
national rule the tool states is shown only as a note and drives no calculation.

| Thing stated | Where it comes from | Source (checked 2026-12-29) |
|---|---|---|
| Loudspeaker / PA needs written permission; no use 10 p.m.–6 a.m. except in closed premises; a State may permit use to midnight on limited occasions (2002 amendment) | Noise Pollution (Regulation and Control) Rules, 2000, rule 5 | [dpcc.delhi.gov.in (rules text)](https://dpcc.delhi.gov.in/sites/default/files/DPCC/generic_multiple_files/noisef.pdf) |
| Temporary liquor licence is state-specific (e.g. Delhi Excise "P-10" for serving liquor at a function) | Shown as an example only, not a national rule | [Delhi Excise / press report](https://www.business-standard.com/india-news/delhi-excise-dept-asks-people-to-get-p-10-license-for-liquor-in-weddings-123121101376_1.html) |
| Fire NOC, police permission, temporary-structure sign-off, and all lead times | **Not** sourced to any published national figure — shipped as unverified conventions for you to confirm locally | — |

All lead times, which permits apply, and the document lists are **user-editable
parameters** shown as unverified in the interface until you confirm them.

## Install and run

Requires **Go 1.25+**. From the repository folder:

```sh
go run .
```

Then open the address it prints (default `http://127.0.0.1:8080`). Options:

- `-data /path/to/your-events.json` — where to keep the data file (back it up by
  copying this file; restore by putting it back).
- `-addr 127.0.0.1:9000` — a different local address.

Run the tests with `go test ./...`.

## Scope and accuracy — what it does NOT do

- It does **not** file anything, submit applications, or contact any government
  system, and it never makes an outbound network call.
- It does **not** make anyone compliant, certified or eligible. A "granted" board
  means the permits *you listed* are in hand — it does **not** mean your list is
  complete, and it does **not** make the event lawful. Confirm the full set of
  permissions with your local fire service, police and excise office.
- It can only judge the permits you enter. A required permit you never add cannot
  appear on the board; the starting-list "gaps" are shown to prompt you, not as a
  finding that you are breaking the law.
- The CSV it exports is this tool's own working layout for carrying the board to
  an office or a spreadsheet — it is **not** a prescribed form and must not be
  filed as one.
- No permit paper is uploaded or stored; the tool holds only a reference number
  and notes you type.

## License

MIT. See [LICENSE](LICENSE).
