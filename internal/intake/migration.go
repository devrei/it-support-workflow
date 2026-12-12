package intake

import (
	"context"
	"fmt"
)

func (s *Store) migrate(ctx context.Context) error {
	_, err := s.db.ExecContext(ctx, `
		CREATE TABLE IF NOT EXISTS intake_tickets (
			id TEXT PRIMARY KEY,
			session_id TEXT NOT NULL,
			requester TEXT NOT NULL CHECK(length(requester) BETWEEN 1 AND 60),
			department TEXT NOT NULL CHECK(length(department) BETWEEN 1 AND 60),
			title TEXT NOT NULL CHECK(length(title) BETWEEN 4 AND 100),
			request TEXT NOT NULL CHECK(length(request) BETWEEN 12 AND 800),
			category TEXT NOT NULL,
			priority TEXT NOT NULL,
			request_kind TEXT NOT NULL DEFAULT 'Something is broken',
			impact TEXT NOT NULL DEFAULT 'One person',
			urgency TEXT NOT NULL DEFAULT 'Workaround available',
			ticket_type TEXT NOT NULL DEFAULT 'Incident',
			support_level TEXT NOT NULL DEFAULT 'Tier 1',
			routing_queue TEXT NOT NULL DEFAULT 'Service Desk',
			sla_target TEXT NOT NULL DEFAULT '1 business day',
			created_at INTEGER NOT NULL
		);
		CREATE INDEX IF NOT EXISTS intake_tickets_session_created
		ON intake_tickets(session_id, created_at DESC);
	`)
	if err != nil {
		return fmt.Errorf("migrate intake database: %w", err)
	}

	// CREATE TABLE does not modify databases created by an earlier demo build.
	// These additive migrations preserve any still-live, session-scoped tickets.
	columns := []struct{ name, definition string }{
		{"request_kind", "TEXT NOT NULL DEFAULT 'Something is broken'"},
		{"impact", "TEXT NOT NULL DEFAULT 'One person'"},
		{"urgency", "TEXT NOT NULL DEFAULT 'Workaround available'"},
		{"ticket_type", "TEXT NOT NULL DEFAULT 'Incident'"},
		{"support_level", "TEXT NOT NULL DEFAULT 'Tier 1'"},
		{"routing_queue", "TEXT NOT NULL DEFAULT 'Service Desk'"},
		{"sla_target", "TEXT NOT NULL DEFAULT '1 business day'"},
	}
	for _, column := range columns {
		present, err := s.hasColumn(ctx, "intake_tickets", column.name)
		if err != nil {
			return err
		}
		if !present {
			if _, err := s.db.ExecContext(ctx, "ALTER TABLE intake_tickets ADD COLUMN "+column.name+" "+column.definition); err != nil {
				return fmt.Errorf("add intake column %s: %w", column.name, err)
			}
		}
	}
	return nil
}

func (s *Store) hasColumn(ctx context.Context, table string, column string) (bool, error) {
	// table and column come only from migration constants above; neither value
	// is derived from a request or other untrusted input.
	rows, err := s.db.QueryContext(ctx, "PRAGMA table_info("+table+")")
	if err != nil {
		return false, fmt.Errorf("inspect intake schema: %w", err)
	}
	defer rows.Close()
	for rows.Next() {
		var cid int
		var name, dataType string
		var notNull, primaryKey int
		var defaultValue any
		if err := rows.Scan(&cid, &name, &dataType, &notNull, &defaultValue, &primaryKey); err != nil {
			return false, fmt.Errorf("scan intake schema: %w", err)
		}
		if name == column {
			return true, nil
		}
	}
	return false, rows.Err()
}
