package usage

import (
	"context"
	"database/sql"
	"fmt"

	"github.com/zalshy/tkt/internal/models"
)

// Execer is the minimal interface required by Append.
type Execer interface {
	ExecContext(ctx context.Context, query string, args ...any) (sql.Result, error)
}

// Append inserts a new usage entry for the ticket in u.
// u.Tokens must be > 0.
func Append(ctx context.Context, u models.UsageEntry, db Execer) error {
	if u.Tokens <= 0 {
		return fmt.Errorf("usage.Append: tokens must be > 0")
	}
	const q = `INSERT INTO ticket_usage (ticket_id, session_name, tokens, tools, duration_ms, agent, label, model, turns, input_tokens, output_tokens, done_for)
VALUES (?, ?, ?, ?, ?, ?, ?, NULLIF(?, ''), ?, ?, ?, NULLIF(?, ''))`
	if _, err := db.ExecContext(ctx, q, u.TicketID, u.SessionName, u.Tokens, u.Tools, u.DurationMs, u.Agent, u.Label, u.Model, u.Turns, u.Input, u.Output, u.DoneFor); err != nil {
		return fmt.Errorf("usage.Append: %w", err)
	}
	return nil
}

// GetForTicket returns all non-deleted usage entries for the given ticket,
// ordered by created_at ascending. Returns a non-nil empty slice when no rows exist.
func GetForTicket(ctx context.Context, ticketID int64, db *sql.DB) ([]models.UsageEntry, error) {
	const q = `SELECT id, ticket_id, session_name, tokens, tools, duration_ms, agent, label, created_at, deleted_at,
	COALESCE(model, ''), turns, input_tokens, output_tokens, COALESCE(done_for, 'implementer')
FROM ticket_usage
WHERE ticket_id = ? AND deleted_at IS NULL
ORDER BY created_at ASC`
	rows, err := db.QueryContext(ctx, q, ticketID)
	if err != nil {
		return nil, fmt.Errorf("usage.GetForTicket: %w", err)
	}
	defer rows.Close()
	result := []models.UsageEntry{}
	for rows.Next() {
		var u models.UsageEntry
		if err := rows.Scan(&u.ID, &u.TicketID, &u.SessionName, &u.Tokens, &u.Tools, &u.DurationMs, &u.Agent, &u.Label, &u.CreatedAt, &u.DeletedAt, &u.Model, &u.Turns, &u.Input, &u.Output, &u.DoneFor); err != nil {
			return nil, fmt.Errorf("usage.GetForTicket: scan: %w", err)
		}
		result = append(result, u)
	}
	return result, rows.Err()
}
