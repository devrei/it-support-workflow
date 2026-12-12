package intake

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"path/filepath"
	"time"

	"github.com/devrei/it-support-workflow/internal/support"
	_ "modernc.org/sqlite"
)

const (
	retentionPeriod = 24 * time.Hour
	maximumTickets  = 100
)

// ErrNotFound reports that a temporary ticket is absent from the given session.
var ErrNotFound = errors.New("intake ticket not found")

// Submission is the requester-provided input to deterministic routing.
type Submission struct {
	ID          string
	SessionID   string
	Requester   string
	Department  string
	Title       string
	Request     string
	Category    string
	RequestKind string
	Impact      string
	Urgency     string
}

// Categories is the closed set of service areas accepted by intake validation.
var Categories = []string{
	"Identity and access",
	"Permissions and access",
	"Software and licensing",
	"Device support",
	"Email and collaboration",
	"Network and VPN",
	"Security concern",
	"Service outage",
}

// Store persists bounded, disposable intake tickets in SQLite.
type Store struct {
	db  *sql.DB
	now func() time.Time
}

// Open connects to SQLite and applies additive schema migrations.
func Open(path string, now func() time.Time) (*Store, error) {
	dsn := fmt.Sprintf("file:%s?_pragma=busy_timeout(5000)&_pragma=journal_mode(WAL)&_pragma=foreign_keys(1)", filepath.ToSlash(path))
	db, err := sql.Open("sqlite", dsn)
	if err != nil {
		return nil, fmt.Errorf("open sqlite: %w", err)
	}
	db.SetMaxOpenConns(1)

	store := &Store{db: db, now: now}
	if err := store.migrate(context.Background()); err != nil {
		_ = db.Close()
		return nil, err
	}
	return store, nil
}

// Close releases the SQLite connection.
func (s *Store) Close() error {
	return s.db.Close()
}

// Create routes and persists a submission while enforcing retention and size caps.
func (s *Store) Create(ctx context.Context, submission Submission) (support.Ticket, error) {
	routing := Route(submission)
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return support.Ticket{}, fmt.Errorf("begin intake transaction: %w", err)
	}
	defer func() { _ = tx.Rollback() }()

	now := s.now().UTC()
	if _, err := tx.ExecContext(ctx, `DELETE FROM intake_tickets WHERE created_at < ?`, now.Add(-retentionPeriod).Unix()); err != nil {
		return support.Ticket{}, fmt.Errorf("expire intake tickets: %w", err)
	}
	if _, err := tx.ExecContext(ctx, `
		INSERT INTO intake_tickets (
			id, session_id, requester, department, title, request, category,
			request_kind, impact, urgency, priority, ticket_type, support_level, routing_queue, sla_target, created_at
		) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
	`, submission.ID, submission.SessionID, submission.Requester, submission.Department, submission.Title,
		submission.Request, submission.Category, submission.RequestKind, submission.Impact, submission.Urgency,
		routing.Priority, routing.TicketType, routing.SupportLevel, routing.Queue, routing.SLATarget, now.Unix()); err != nil {
		return support.Ticket{}, fmt.Errorf("insert intake ticket: %w", err)
	}
	if _, err := tx.ExecContext(ctx, `
		DELETE FROM intake_tickets
		WHERE id IN (
			SELECT id FROM intake_tickets ORDER BY created_at DESC, id DESC LIMIT -1 OFFSET ?
		)
	`, maximumTickets); err != nil {
		return support.Ticket{}, fmt.Errorf("bound intake tickets: %w", err)
	}
	if err := tx.Commit(); err != nil {
		return support.Ticket{}, fmt.Errorf("commit intake ticket: %w", err)
	}

	return submissionTicket(submission, now), nil
}

// Tickets returns only temporary tickets belonging to sessionID.
func (s *Store) Tickets(ctx context.Context, sessionID string) ([]support.Ticket, error) {
	if err := s.expire(ctx); err != nil {
		return nil, err
	}
	rows, err := s.db.QueryContext(ctx, `
		SELECT id, requester, department, title, request, category, request_kind, impact, urgency,
		       priority, ticket_type, support_level, routing_queue, sla_target, created_at
		FROM intake_tickets
		WHERE session_id = ?
		ORDER BY created_at DESC, id DESC
	`, sessionID)
	if err != nil {
		return nil, fmt.Errorf("query intake tickets: %w", err)
	}
	defer rows.Close()

	var tickets []support.Ticket
	for rows.Next() {
		ticket, err := scanTicket(rows, sessionID)
		if err != nil {
			return nil, err
		}
		tickets = append(tickets, ticket)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate intake tickets: %w", err)
	}
	return tickets, nil
}

// Ticket returns one temporary ticket only when both its ID and session match.
func (s *Store) Ticket(ctx context.Context, sessionID string, id string) (support.Ticket, error) {
	row := s.db.QueryRowContext(ctx, `
		SELECT id, requester, department, title, request, category, request_kind, impact, urgency,
		       priority, ticket_type, support_level, routing_queue, sla_target, created_at
		FROM intake_tickets
		WHERE session_id = ? AND id = ?
	`, sessionID, id)
	ticket, err := scanTicket(row, sessionID)
	if errors.Is(err, sql.ErrNoRows) {
		return support.Ticket{}, ErrNotFound
	}
	return ticket, err
}

// Delete removes a temporary ticket without crossing the session boundary.
func (s *Store) Delete(ctx context.Context, sessionID string, id string) error {
	result, err := s.db.ExecContext(ctx, `DELETE FROM intake_tickets WHERE session_id = ? AND id = ?`, sessionID, id)
	if err != nil {
		return fmt.Errorf("delete intake ticket: %w", err)
	}
	rows, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("count deleted intake tickets: %w", err)
	}
	if rows == 0 {
		return ErrNotFound
	}
	return nil
}

func (s *Store) expire(ctx context.Context) error {
	_, err := s.db.ExecContext(ctx, `DELETE FROM intake_tickets WHERE created_at < ?`, s.now().UTC().Add(-retentionPeriod).Unix())
	if err != nil {
		return fmt.Errorf("expire intake tickets: %w", err)
	}
	return nil
}

type scanner interface {
	Scan(dest ...any) error
}

func scanTicket(row scanner, sessionID string) (support.Ticket, error) {
	var submission Submission
	var priority, ticketType, supportLevel, routingQueue, slaTarget string
	var createdAtUnix int64
	submission.SessionID = sessionID
	if err := row.Scan(
		&submission.ID,
		&submission.Requester,
		&submission.Department,
		&submission.Title,
		&submission.Request,
		&submission.Category,
		&submission.RequestKind,
		&submission.Impact,
		&submission.Urgency,
		&priority,
		&ticketType,
		&supportLevel,
		&routingQueue,
		&slaTarget,
		&createdAtUnix,
	); err != nil {
		return support.Ticket{}, err
	}
	ticket := submissionTicket(submission, time.Unix(createdAtUnix, 0).UTC())
	ticket.Priority = priority
	ticket.TicketType = ticketType
	ticket.SupportLevel = supportLevel
	ticket.RoutingQueue = routingQueue
	ticket.SLATarget = slaTarget
	return ticket, nil
}

func submissionTicket(submission Submission, createdAt time.Time) support.Ticket {
	routing := Route(submission)
	return support.Ticket{
		ID:               submission.ID,
		Title:            submission.Title,
		Request:          submission.Request,
		Requester:        submission.Requester,
		RequesterRole:    submission.Department,
		Category:         submission.Category,
		Priority:         routing.Priority,
		TicketType:       routing.TicketType,
		SupportLevel:     routing.SupportLevel,
		RoutingQueue:     routing.Queue,
		SLATarget:        routing.SLATarget,
		Device:           "Pending mock device lookup",
		AccountState:     "Pending mock account lookup",
		ProposedAction:   "Review intake and run the permitted diagnostic lookups",
		Permission:       "support.ticket.triage",
		Risk:             "Standard",
		RequiresApproval: false,
		Temporary:        true,
		Status:           "New requester intake",
		Events: []support.Event{{
			At: createdAt, Actor: "Requester portal", Action: "Created ticket", Detail: "Submitted through the synthetic intake form",
		}, {
			At: createdAt, Actor: "Routing policy", Action: "Classified and routed request",
			Detail: routing.TicketType + " · " + routing.SupportLevel + " · " + routing.Queue + " · " + routing.Priority,
		}},
	}
}
