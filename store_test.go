package main

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/sreenivas-sadhu-prabhakara/event-permit-noc-tracker/internal/events"
)

// Persistence: what is written survives a reopen, which is the "restart and it
// is still there" promise.
func TestStoreRoundTrip(t *testing.T) {
	path := filepath.Join(t.TempDir(), "data.json")
	store, err := OpenStore(path)
	if err != nil {
		t.Fatal(err)
	}
	if err := store.Write(func(r *events.Register) error {
		_, err := r.PutEvent(events.Event{Name: "Rao wedding", Date: events.MustParseDate("2027-01-20")})
		return err
	}); err != nil {
		t.Fatal(err)
	}

	reopened, err := OpenStore(path)
	if err != nil {
		t.Fatal(err)
	}
	reopened.Read(func(r *events.Register) {
		if len(r.Events) != 1 || r.Events[0].Name != "Rao wedding" {
			t.Errorf("event did not survive the reopen: %+v", r.Events)
		}
	})
}

// R6 / trap 23: a file that exists but is empty or corrupt must be refused, not
// opened as a blank register that silently discards whatever was there.
func TestStoreRefusesEmptyFile(t *testing.T) {
	path := filepath.Join(t.TempDir(), "data.json")
	if err := os.WriteFile(path, []byte{}, 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := OpenStore(path); err == nil {
		t.Error("an empty data file should be refused, not opened as new")
	}
}

func TestStoreRefusesCorruptFile(t *testing.T) {
	path := filepath.Join(t.TempDir(), "data.json")
	if err := os.WriteFile(path, []byte(`{"events":[{"name":`), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := OpenStore(path); err == nil {
		t.Error("a truncated/corrupt data file should be refused")
	}
}

// A failed write must leave the previous good file and in-memory state intact.
func TestStoreWriteRollsBackOnError(t *testing.T) {
	path := filepath.Join(t.TempDir(), "data.json")
	store, _ := OpenStore(path)
	_ = store.Write(func(r *events.Register) error {
		_, err := r.PutEvent(events.Event{Name: "Keeper", Date: events.MustParseDate("2027-01-20")})
		return err
	})
	// a write whose fn fails must not change anything
	err := store.Write(func(r *events.Register) error {
		_, _ = r.PutEvent(events.Event{Name: "Transient", Date: events.MustParseDate("2027-02-20")})
		return errFail
	})
	if err != errFail {
		t.Fatalf("expected the fn error to surface, got %v", err)
	}
	store.Read(func(r *events.Register) {
		if len(r.Events) != 1 {
			t.Errorf("a failed write changed memory: %d events", len(r.Events))
		}
	})
}

var errFail = os.ErrInvalid
