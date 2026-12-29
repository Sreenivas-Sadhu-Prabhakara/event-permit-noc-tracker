package events

import (
	"bytes"
	"encoding/csv"
	"testing"
)

func TestWriteBoardCSV(t *testing.T) {
	r, id := seedEvent(t)
	_, _ = r.PutPermit(id, Permit{Kind: "fire-noc", Label: "Fire NOC", Authority: "Fire service", Blocking: true, LeadDays: 30, Stage: StageGranted})
	_, _ = r.PutPermit(id, Permit{Kind: "liquor", Label: "Liquor", Blocking: true, LeadDays: 21, Stage: StageTodo})

	var buf bytes.Buffer
	if err := r.WriteBoardCSV(&buf, id, MustParseDate("2026-12-01")); err != nil {
		t.Fatal(err)
	}
	rows, err := csv.NewReader(&buf).ReadAll()
	if err != nil {
		t.Fatalf("the CSV must parse: %v", err)
	}
	if len(rows) != 3 { // header + 2 permits
		t.Fatalf("expected header + 2 rows, got %d", len(rows))
	}
	if rows[0][0] != "event" || rows[0][9] != "apply_by" {
		t.Errorf("header columns unexpected: %v", rows[0])
	}
	// board is worst-first: the ungranted liquor permit (overdue) sorts above
	// the granted fire NOC
	if rows[1][5] != "Liquor" {
		t.Errorf("worst-first: expected Liquor first, got %q", rows[1][5])
	}
}
