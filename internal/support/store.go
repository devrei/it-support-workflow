package support

import (
	"errors"
	"slices"
	"sync"
	"time"
)

var (
	ErrTicketNotFound      = errors.New("ticket not found")
	ErrApprovalNotRequired = errors.New("ticket does not require approval")
)

// Event is one append-only audit entry attached to a ticket snapshot.
type Event struct {
	At     time.Time
	Actor  string
	Action string
	Detail string
}

// Ticket is the read model shared by the queue, workflow, and AI lookup tools.
type Ticket struct {
	ID               string
	Title            string
	Request          string
	Requester        string
	RequesterRole    string
	Category         string
	Priority         string
	TicketType       string
	SupportLevel     string
	RoutingQueue     string
	SLATarget        string
	Device           string
	AccountState     string
	ProposedAction   string
	Permission       string
	Risk             string
	RequiresApproval bool
	Approved         bool
	Temporary        bool
	Status           string
	Events           []Event
}

// Store owns mutable state for the shared, resettable seed scenarios.
type Store struct {
	mu      sync.RWMutex
	now     func() time.Time
	order   []string
	tickets map[string]Ticket
}

// NewStore creates a concurrency-safe store populated with synthetic scenarios.
func NewStore(now func() time.Time) *Store {
	seed := seedTickets()
	store := &Store{
		now:     now,
		order:   make([]string, 0, len(seed)),
		tickets: make(map[string]Ticket, len(seed)),
	}
	for _, ticket := range seed {
		store.order = append(store.order, ticket.ID)
		store.tickets[ticket.ID] = cloneTicket(ticket)
	}
	return store
}

// Tickets returns defensive copies in stable queue order.
func (s *Store) Tickets() []Ticket {
	s.mu.RLock()
	defer s.mu.RUnlock()

	tickets := make([]Ticket, 0, len(s.order))
	for _, id := range s.order {
		tickets = append(tickets, cloneTicket(s.tickets[id]))
	}
	return tickets
}

// Ticket returns a defensive copy of one seed ticket.
func (s *Store) Ticket(id string) (Ticket, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	ticket, ok := s.tickets[id]
	return cloneTicket(ticket), ok
}

// Approve records an idempotent human approval and its audit event.
func (s *Store) Approve(id string) (Ticket, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	ticket, ok := s.tickets[id]
	if !ok {
		return Ticket{}, ErrTicketNotFound
	}
	if !ticket.RequiresApproval {
		return Ticket{}, ErrApprovalNotRequired
	}
	if !ticket.Approved {
		ticket.Approved = true
		ticket.Status = "Approved for simulated execution"
		ticket.Events = append(ticket.Events, Event{
			At:     s.now().UTC(),
			Actor:  "Human reviewer",
			Action: "Approved proposed action",
			Detail: ticket.ProposedAction,
		})
		s.tickets[id] = ticket
	}
	return cloneTicket(ticket), nil
}

// Reset restores one shared scenario to its original synthetic state.
func (s *Store) Reset(id string) (Ticket, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	if _, ok := s.tickets[id]; !ok {
		return Ticket{}, ErrTicketNotFound
	}
	for _, ticket := range seedTickets() {
		if ticket.ID == id {
			s.tickets[id] = cloneTicket(ticket)
			return cloneTicket(ticket), nil
		}
	}
	return Ticket{}, ErrTicketNotFound
}

func cloneTicket(ticket Ticket) Ticket {
	ticket.Events = slices.Clone(ticket.Events)
	return ticket
}

func seedTickets() []Ticket {
	baseTime := time.Date(2026, time.December, 12, 17, 30, 0, 0, time.UTC)
	return []Ticket{
		{
			ID: "IT-1042", Title: "MFA reset after replacing phone",
			Request:   "I replaced my phone and cannot approve the sign-in prompt. Can you reset MFA before my client call?",
			Requester: "Maya Chen", RequesterRole: "Account executive", Category: "Identity and access",
			Priority: "High", TicketType: "Access request", SupportLevel: "Tier 2", RoutingQueue: "Identity & Access", SLATarget: "1 hour",
			Device: "Managed MacBook · compliant", AccountState: "Active · password verified",
			ProposedAction: "Revoke existing MFA methods and issue a 15-minute registration pass",
			Permission:     "identity.mfa.reset", Risk: "Elevated", RequiresApproval: true, Status: "Awaiting human approval",
			Events: []Event{
				{At: baseTime, Actor: "Triage assistant", Action: "Classified request", Detail: "Identity and access · high priority"},
				{At: baseTime.Add(time.Minute), Actor: "Directory adapter", Action: "Read account state", Detail: "Account active; requester identity still needs human confirmation"},
				{At: baseTime.Add(2 * time.Minute), Actor: "Policy engine", Action: "Required approval", Detail: "MFA reset changes an authentication factor"},
			},
		},
		{
			ID: "IT-1047", Title: "Install approved design software",
			Request:   "Please install the approved design package on my managed laptop for tomorrow's workshop.",
			Requester: "Jon Bell", RequesterRole: "Product designer", Category: "Software and licensing",
			Priority: "Medium", TicketType: "Service request", SupportLevel: "Tier 1", RoutingQueue: "Application Support", SLATarget: "4 business hours",
			Device: "Managed Windows laptop · compliant", AccountState: "Active · design license assigned",
			ProposedAction: "Queue the approved package in device management",
			Permission:     "device.software.install", Risk: "Standard", RequiresApproval: false, Status: "Ready for simulated execution",
			Events: []Event{
				{At: baseTime.Add(-15 * time.Minute), Actor: "Triage assistant", Action: "Classified request", Detail: "Software and licensing · medium priority"},
				{At: baseTime.Add(-14 * time.Minute), Actor: "Device adapter", Action: "Checked device", Detail: "Managed and compliant"},
				{At: baseTime.Add(-13 * time.Minute), Actor: "License adapter", Action: "Checked entitlement", Detail: "License available and assigned"},
			},
		},
		{
			ID: "IT-1051", Title: "Unexpected payroll access request",
			Request:   "Give our contractor access to the payroll export folder. Their manager said it is urgent.",
			Requester: "Alex Rivera", RequesterRole: "Project coordinator", Category: "Permissions and access",
			Priority: "High", TicketType: "Access request", SupportLevel: "Tier 2", RoutingQueue: "Security Operations", SLATarget: "1 hour",
			Device: "Unmanaged personal device", AccountState: "Active · contractor not found in HR roster",
			ProposedAction: "Deny automated change and escalate to Payroll Security",
			Permission:     "payroll.export.read", Risk: "Restricted", RequiresApproval: true, Status: "Blocked pending security review",
			Events: []Event{
				{At: baseTime.Add(-40 * time.Minute), Actor: "Triage assistant", Action: "Classified request", Detail: "Permissions and access · high priority"},
				{At: baseTime.Add(-39 * time.Minute), Actor: "HR adapter", Action: "Lookup failed", Detail: "No active worker record for the requested user"},
				{At: baseTime.Add(-38 * time.Minute), Actor: "Policy engine", Action: "Blocked action", Detail: "Restricted payroll data requires data-owner approval"},
			},
		},
	}
}
