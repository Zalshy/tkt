package session

import (
	"database/sql"
	"fmt"

	"github.com/zalshy/tkt/internal/models"
)

// Activate creates the implementer session called name, or makes the existing one
// active again. It does not touch the .tkt/session file.
func Activate(name string, tx *sql.Tx) (*models.Session, error) {
	s := models.Session{Name: name, EffectiveRole: models.RoleImplementer}
	err := tx.QueryRow(
		`INSERT INTO sessions (id, role, name, created_at, last_active)
		 VALUES (?, ?, ?, datetime('now'), datetime('now'))
		 ON CONFLICT(name) DO UPDATE SET last_active = datetime('now'), expired_at = NULL
		 RETURNING id, role`,
		GenerateULID(), string(models.RoleImplementer), name,
	).Scan(&s.ID, &s.Role)
	if err != nil {
		return nil, fmt.Errorf("session.Activate: %w", err)
	}
	// The caller rolls back, so the other session stays as it was.
	if s.Role != models.RoleImplementer {
		return nil, fmt.Errorf("session %s already exists with role %s", name, s.Role)
	}
	return &s, nil
}
