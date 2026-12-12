package intake

import (
	"context"
	"errors"
	"path/filepath"
	"testing"
	"time"
)

func TestTicketsAreIsolatedBySession(t *testing.T) {
	now := time.Date(2026, time.December, 12, 21, 0, 0, 0, time.UTC)
	store, err := Open(filepath.Join(t.TempDir(), "intake.db"), func() time.Time { return now })
	if err != nil {
		t.Fatalf("Open() error = %v", err)
	}
	t.Cleanup(func() { _ = store.Close() })

	_, err = store.Create(context.Background(), Submission{
		ID: "DEMO-1001", SessionID: "session-a", Requester: "Demo person", Department: "Design",
		Title: "Cannot connect to VPN", Request: "The VPN stopped connecting after the latest update.",
		Category: "Network and VPN", RequestKind: "Something is broken", Impact: "One person", Urgency: "Work blocked",
	})
	if err != nil {
		t.Fatalf("Create() error = %v", err)
	}

	for session, want := range map[string]int{"session-a": 1, "session-b": 0} {
		tickets, err := store.Tickets(context.Background(), session)
		if err != nil {
			t.Fatalf("Tickets(%q) error = %v", session, err)
		}
		if got := len(tickets); got != want {
			t.Fatalf("Tickets(%q) count = %d, want %d", session, got, want)
		}
	}
}

func TestExpiredTicketsAreRemoved(t *testing.T) {
	now := time.Date(2026, time.December, 12, 21, 0, 0, 0, time.UTC)
	store, err := Open(filepath.Join(t.TempDir(), "intake.db"), func() time.Time { return now })
	if err != nil {
		t.Fatalf("Open() error = %v", err)
	}
	t.Cleanup(func() { _ = store.Close() })

	_, err = store.Create(context.Background(), Submission{
		ID: "DEMO-1002", SessionID: "session-a", Requester: "Demo person", Department: "Finance",
		Title: "Application access needed", Request: "Please add the reporting application to my account.",
		Category: "Permissions and access", RequestKind: "Access or change request", Impact: "One person", Urgency: "Workaround available",
	})
	if err != nil {
		t.Fatalf("Create() error = %v", err)
	}

	now = now.Add(25 * time.Hour)
	tickets, err := store.Tickets(context.Background(), "session-a")
	if err != nil {
		t.Fatalf("Tickets() error = %v", err)
	}
	if len(tickets) != 0 {
		t.Fatalf("expired ticket count = %d, want 0", len(tickets))
	}
}

func TestDeleteIsSessionScoped(t *testing.T) {
	store, err := Open(filepath.Join(t.TempDir(), "intake.db"), time.Now)
	if err != nil {
		t.Fatalf("Open() error = %v", err)
	}
	t.Cleanup(func() { _ = store.Close() })
	submission := Submission{
		ID: "DEMO-1003", SessionID: "session-a", Requester: "Demo person", Department: "Operations",
		Title: "Temporary test request", Request: "This fictional request should be removable.",
		Category: "Device support", RequestKind: "Something is broken", Impact: "One person", Urgency: "Workaround available",
	}
	if _, err := store.Create(context.Background(), submission); err != nil {
		t.Fatalf("Create() error = %v", err)
	}
	if err := store.Delete(context.Background(), "session-b", submission.ID); !errors.Is(err, ErrNotFound) {
		t.Fatalf("other-session Delete() error = %v, want ErrNotFound", err)
	}
	if err := store.Delete(context.Background(), "session-a", submission.ID); err != nil {
		t.Fatalf("same-session Delete() error = %v", err)
	}
}

func TestCreatePersistsDerivedRouting(t *testing.T) {
	store, err := Open(filepath.Join(t.TempDir(), "intake.db"), time.Now)
	if err != nil {
		t.Fatalf("Open() error = %v", err)
	}
	t.Cleanup(func() { _ = store.Close() })
	submission := Submission{
		ID: "DEMO-1004", SessionID: "session-a", Requester: "Demo person", Department: "Operations",
		Title: "Team cannot reach VPN", Request: "Our fictional operations team is blocked from the VPN.",
		Category: "Network and VPN", RequestKind: "Something is broken", Impact: "A team", Urgency: "Time-critical operations",
	}
	if _, err := store.Create(context.Background(), submission); err != nil {
		t.Fatalf("Create() error = %v", err)
	}
	ticket, err := store.Ticket(context.Background(), "session-a", submission.ID)
	if err != nil {
		t.Fatalf("Ticket() error = %v", err)
	}
	if ticket.Priority != "High" || ticket.SupportLevel != "Tier 2" || ticket.RoutingQueue != "Network Operations" {
		t.Fatalf("persisted routing = %s, %s, %s", ticket.Priority, ticket.SupportLevel, ticket.RoutingQueue)
	}
}
