package state

import (
	"context"
	"database/sql"
	"fmt"

	ilog "github.com/zalshy/tkt/internal/log"
	"github.com/zalshy/tkt/internal/models"
	"github.com/zalshy/tkt/internal/session"
)

// Start activates the session impl-<id> and moves a TODO ticket on as that
// session, in one transaction. It returns the state the ticket is then in.
func Start(ticketID int64, by *models.Session, db *sql.DB) (models.Status, error) {
	tx, err := db.Begin()
	if err != nil {
		return "", fmt.Errorf("state.Start: begin tx: %w", err)
	}
	defer tx.Rollback() //nolint:errcheck

	// This write comes first: it takes the lock, so a second start waits and then
	// reads the new status.
	agent, err := session.Activate(fmt.Sprintf("impl-%d", ticketID), tx)
	if err != nil {
		return "", err
	}

	var from models.Status
	var tier string
	if err := tx.QueryRow(
		`SELECT status, tier FROM tickets WHERE id = ? AND deleted_at IS NULL`, ticketID,
	).Scan(&from, &tier); err != nil {
		return "", fmt.Errorf("state.Start: load ticket: %w", err)
	}

	to := from
	switch from {
	case models.StatusTodo:
		if to, err = NextState(from, tier); err != nil {
			return "", err
		}
		if _, err := tx.Exec(
			`UPDATE tickets SET status = ?, updated_at = datetime('now') WHERE id = ?`, string(to), ticketID,
		); err != nil {
			return "", fmt.Errorf("state.Start: update ticket: %w", err)
		}
		fromStr, toStr := string(from), string(to)
		// Logged as the agent, so that the architect can still approve its plan.
		if err := ilog.Append(context.Background(), ticketID, "transition", "started by "+by.Name, &fromStr, &toStr, agent, false, tx); err != nil {
			return "", fmt.Errorf("state.Start: log append: %w", err)
		}
	case models.StatusPlanning, models.StatusInProgress:
	default:
		return "", fmt.Errorf("ticket #%d is %s; only TODO, PLANNING and IN_PROGRESS tickets can be started", ticketID, from)
	}

	if err := tx.Commit(); err != nil {
		return "", fmt.Errorf("state.Start: commit: %w", err)
	}
	return to, nil
}
