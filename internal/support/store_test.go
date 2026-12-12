package support

import (
	"testing"
	"time"
)

func TestApproveAddsOneAuditEvent(t *testing.T) {
	now := time.Date(2026, time.December, 12, 20, 0, 0, 0, time.UTC)
	store := NewStore(func() time.Time { return now })

	before, ok := store.Ticket("IT-1042")
	if !ok {
		t.Fatal("seed ticket not found")
	}
	after, err := store.Approve("IT-1042")
	if err != nil {
		t.Fatalf("Approve() error = %v", err)
	}

	if !after.Approved {
		t.Error("Approve() did not mark ticket approved")
	}
	if got, want := len(after.Events), len(before.Events)+1; got != want {
		t.Fatalf("event count = %d, want %d", got, want)
	}
	if got := after.Events[len(after.Events)-1].At; !got.Equal(now) {
		t.Fatalf("approval event time = %v, want %v", got, now)
	}

	again, err := store.Approve("IT-1042")
	if err != nil {
		t.Fatalf("second Approve() error = %v", err)
	}
	if got, want := len(again.Events), len(after.Events); got != want {
		t.Fatalf("second approval event count = %d, want %d", got, want)
	}
}

func TestResetRestoresScenario(t *testing.T) {
	store := NewStore(time.Now)
	if _, err := store.Approve("IT-1042"); err != nil {
		t.Fatalf("Approve() error = %v", err)
	}

	ticket, err := store.Reset("IT-1042")
	if err != nil {
		t.Fatalf("Reset() error = %v", err)
	}
	if ticket.Approved {
		t.Error("Reset() left ticket approved")
	}
	if ticket.Status != "Awaiting human approval" {
		t.Fatalf("status = %q", ticket.Status)
	}
}
