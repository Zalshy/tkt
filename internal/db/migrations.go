package db

import (
	"database/sql"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"

	"github.com/zalshy/tkt/internal/project"
)

// migrations is an ordered slice of SQL migration batches.
// Each entry is a slice of statements that form a single atomic migration.
// migrations[0] = V1, migrations[1] = V2, etc.
//
// V1 is frozen inline — the constants it originally referenced have been removed
// from schema.go. Migration history must never depend on mutable constants.
//
// Migrations added after V20 in this release may only add columns and tables:
// v0.6.0 opens newer databases without a warning.
var migrations = [][]string{
	// V1 — full initial schema: 5 tables + 7 indexes.
	{
		`
CREATE TABLE tickets (
    id          INTEGER PRIMARY KEY AUTOINCREMENT,
    title       TEXT NOT NULL,
    description TEXT NOT NULL DEFAULT '',
    plan        TEXT NOT NULL DEFAULT '',
    status      TEXT NOT NULL DEFAULT 'TODO',
    created_by  TEXT NOT NULL,
    created_at  DATETIME NOT NULL DEFAULT (datetime('now')),
    updated_at  DATETIME NOT NULL DEFAULT (datetime('now')),
    deleted_at  DATETIME NULL
)`,
		`
CREATE TABLE ticket_events (
    id          INTEGER PRIMARY KEY AUTOINCREMENT,
    ticket_id   INTEGER NOT NULL REFERENCES tickets(id),
    from_state  TEXT NOT NULL,
    to_state    TEXT NOT NULL,
    session_id  TEXT NOT NULL,
    note        TEXT NOT NULL,
    created_at  DATETIME NOT NULL DEFAULT (datetime('now')),
    deleted_at  DATETIME NULL
)`,
		`
CREATE TABLE ticket_comments (
    id          INTEGER PRIMARY KEY AUTOINCREMENT,
    ticket_id   INTEGER NOT NULL REFERENCES tickets(id),
    session_id  TEXT NOT NULL,
    body        TEXT NOT NULL,
    created_at  DATETIME NOT NULL DEFAULT (datetime('now')),
    deleted_at  DATETIME NULL
)`,
		`
CREATE TABLE sessions (
    id          TEXT PRIMARY KEY,
    role        TEXT NOT NULL,
    name        TEXT NOT NULL,
    created_at  DATETIME NOT NULL DEFAULT (datetime('now')),
    last_active DATETIME NOT NULL DEFAULT (datetime('now')),
    expired_at  DATETIME NULL
)`,
		`
CREATE TABLE project_context (
    id         INTEGER PRIMARY KEY AUTOINCREMENT,
    title      TEXT NOT NULL,
    body       TEXT NOT NULL,
    session_id TEXT NOT NULL,
    created_at DATETIME NOT NULL DEFAULT (datetime('now')),
    updated_at DATETIME NOT NULL DEFAULT (datetime('now')),
    deleted_at DATETIME NULL
)`,
		`
CREATE INDEX idx_ticket_events_ticket_id ON ticket_events(ticket_id)`,
		`
CREATE INDEX idx_ticket_comments_ticket_id ON ticket_comments(ticket_id)`,
		`
CREATE INDEX idx_tickets_status ON tickets(status)`,
		`
CREATE INDEX idx_tickets_deleted_at ON tickets(deleted_at)`,
		`
CREATE INDEX idx_ticket_events_deleted_at ON ticket_events(deleted_at)`,
		`
CREATE INDEX idx_ticket_comments_deleted_at ON ticket_comments(deleted_at)`,
		`
CREATE INDEX idx_project_context_deleted_at ON project_context(deleted_at)`,
	},
	// V2 — replace ticket_events + ticket_comments with unified ticket_log.
	// DROP COLUMN requires SQLite >= 3.35 (modernc.org/sqlite >= 1.18, satisfied by go.mod).
	{
		`ALTER TABLE tickets DROP COLUMN plan`,
		`DROP INDEX IF EXISTS idx_ticket_events_ticket_id`,
		`DROP INDEX IF EXISTS idx_ticket_events_deleted_at`,
		`DROP INDEX IF EXISTS idx_ticket_comments_ticket_id`,
		`DROP INDEX IF EXISTS idx_ticket_comments_deleted_at`,
		`DROP TABLE IF EXISTS ticket_events`,
		`DROP TABLE IF EXISTS ticket_comments`,
		createTableTicketLog,
		createIndexTicketLogTicketID,
		createIndexTicketLogKind,
		createIndexTicketLogDeletedAt,
	},
	// V3 — add ticket_dependencies table for dependency graph feature
	{
		createTableTicketDependencies,
	},
	// V4 — add roles table and seed the two built-in roles.
	{
		createTableRoles,
		`INSERT INTO roles (name, base_role, is_builtin) VALUES ('architect',   'architect',   1)`,
		`INSERT INTO roles (name, base_role, is_builtin) VALUES ('implementer', 'implementer', 1)`,
	},
	// V5 — add tier column to tickets
	{
		`ALTER TABLE tickets ADD COLUMN tier TEXT NOT NULL DEFAULT 'standard'`,
	},
	// V6 — seed monitor built-in role (system-only, not architect or implementer).
	// The roles table has CHECK (base_role IN ('architect', 'implementer')) which
	// must be widened to allow 'monitor'. SQLite cannot drop/alter CHECK constraints
	// in-place, so we recreate the table via the standard rename-copy-drop sequence.
	{
		`CREATE TABLE roles_new (
			name       TEXT PRIMARY KEY,
			base_role  TEXT NOT NULL,
			is_builtin INTEGER NOT NULL DEFAULT 0,
			created_at DATETIME NOT NULL DEFAULT (datetime('now')),
			CHECK (base_role IN ('architect', 'implementer', 'monitor'))
		)`,
		`INSERT INTO roles_new SELECT name, base_role, is_builtin, created_at FROM roles`,
		`DROP TABLE roles`,
		`ALTER TABLE roles_new RENAME TO roles`,
		`INSERT INTO roles (name, base_role, is_builtin) VALUES ('monitor', 'monitor', 1)`,
	},
	// V7 — add missing indexes for common query patterns.
	{
		createIndexTicketsStatusDeletedAt,
		createIndexTicketLogTicketIDKind,
		createIndexTicketDependsDependsOn,
		createIndexSessionsExpiredAt,
	},
	// V8 — introduce ticket_usage table and backfill from ticket_log.
	// Verification in verifyV8Backfill() asserts COUNT parity before commit.
	{
		createTableTicketUsage,
		createIndexTicketUsageTicketIDDeletedAt,
		`INSERT INTO ticket_usage (ticket_id, session_id, tokens, tools, duration_ms, agent, label, created_at)
SELECT
    ticket_id,
    session_id,
    COALESCE(CAST(json_extract(body, '$.tokens')      AS INTEGER), 0),
    COALESCE(CAST(json_extract(body, '$.tools')       AS INTEGER), 0),
    COALESCE(CAST(json_extract(body, '$.duration_ms') AS INTEGER), 0),
    COALESCE(json_extract(body, '$.agent'), ''),
    COALESCE(json_extract(body, '$.label'), ''),
    created_at
FROM ticket_log
WHERE kind = 'usage'
  AND deleted_at IS NULL`,
	},
	// V9 — delete usage rows from ticket_log now that backfill into ticket_usage
	// (V8) has been verified. The data lives in ticket_usage; ticket_log no
	// longer needs these rows.
	{
		`DELETE FROM ticket_log WHERE kind = 'usage'`,
	},
	// V10 — rebuild ticket_log as ticket_log_new with CHECK(kind) and FK(session_id).
	// No DROP or RENAME in this ticket — that is V11 (#153).
	// Verification in verifyV10Backfill asserts COUNT(*) parity before commit.
	{
		createTableTicketLogNew,
		createIndexTicketLogNewTicketID,
		createIndexTicketLogNewKind,
		createIndexTicketLogNewDeletedAt,
		createIndexTicketLogNewTicketIDKind,
		`INSERT INTO ticket_log_new
         (id, ticket_id, session_id, kind, body, from_state, to_state, created_at, deleted_at)
     SELECT
          id, ticket_id, session_id, kind, body, from_state, to_state, created_at, deleted_at
     FROM ticket_log`,
	},
	// V11 — drop old ticket_log, rename ticket_log_new to ticket_log, rebuild canonical indexes.
	// Row-count parity was already asserted by verifyV10Backfill in V10.
	// Order is critical: drop _new indexes before DROP TABLE ticket_log (different table),
	// then drop canonical indexes on ticket_log, then DROP TABLE ticket_log, then RENAME,
	// then recreate canonical indexes on the renamed table.
	{
		`DROP INDEX idx_ticket_log_new_ticket_id`,
		`DROP INDEX idx_ticket_log_new_kind`,
		`DROP INDEX idx_ticket_log_new_deleted_at`,
		`DROP INDEX idx_ticket_log_new_ticket_id_kind`,
		`DROP INDEX idx_ticket_log_ticket_id`,
		`DROP INDEX idx_ticket_log_kind`,
		`DROP INDEX idx_ticket_log_deleted_at`,
		`DROP INDEX idx_ticket_log_ticket_id_kind`,
		`DROP TABLE ticket_log`,
		`ALTER TABLE ticket_log_new RENAME TO ticket_log`,
		createIndexTicketLogTicketID,
		createIndexTicketLogKind,
		createIndexTicketLogDeletedAt,
		createIndexTicketLogTicketIDKind,
	},
	// V12 — rebuild ticket_dependencies as ticket_dependencies_new with DATETIME created_at.
	// No DROP or RENAME in this ticket — that is V13 (#155).
	// Verification in verifyV12Backfill asserts COUNT(*) parity before commit.
	{
		createTableTicketDependenciesNew,
		createIndexTicketDependenciesNewDependsOn,
		`INSERT INTO ticket_dependencies_new
         (ticket_id, depends_on, created_at)
     SELECT
          ticket_id, depends_on, created_at
     FROM ticket_dependencies`,
	},
	// V13 — drop old ticket_dependencies, rename ticket_dependencies_new to ticket_dependencies,
	// rebuild canonical index. Row-count parity was already asserted by verifyV12Backfill in V12.
	{
		`DROP INDEX idx_ticket_dependencies_new_depends_on`,
		`DROP INDEX idx_ticket_dependencies_depends_on`,
		`DROP TABLE ticket_dependencies`,
		`ALTER TABLE ticket_dependencies_new RENAME TO ticket_dependencies`,
		createIndexTicketDependsDependsOn,
	},
	// V14 — add main_type and attention_level columns to tickets.
	{
		`ALTER TABLE tickets ADD COLUMN main_type TEXT NOT NULL DEFAULT ''`,
		`ALTER TABLE tickets ADD COLUMN attention_level INTEGER NOT NULL DEFAULT 0`,
	},
	// V15 — rebuild ticket_log: session_id -> session_name and remove FK.
	{
		`CREATE TEMP TABLE verify_v16_counts AS SELECT COUNT(*) AS source_count FROM ticket_log`,
		createTableTicketLogV16,
		createIndexTicketLogNewTicketID,
		createIndexTicketLogNewKind,
		createIndexTicketLogNewDeletedAt,
		createIndexTicketLogNewTicketIDKind,
		`INSERT INTO ticket_log_new
         (id, ticket_id, session_name, kind, body, from_state, to_state, created_at, deleted_at)
     SELECT
          id, ticket_id, session_id, kind, body, from_state, to_state, created_at, deleted_at
     FROM ticket_log`,
		`DROP INDEX idx_ticket_log_new_ticket_id`,
		`DROP INDEX idx_ticket_log_new_kind`,
		`DROP INDEX idx_ticket_log_new_deleted_at`,
		`DROP INDEX idx_ticket_log_new_ticket_id_kind`,
		`DROP INDEX idx_ticket_log_ticket_id`,
		`DROP INDEX idx_ticket_log_kind`,
		`DROP INDEX idx_ticket_log_deleted_at`,
		`DROP INDEX idx_ticket_log_ticket_id_kind`,
		`DROP TABLE ticket_log`,
		`ALTER TABLE ticket_log_new RENAME TO ticket_log`,
		createIndexTicketLogTicketID,
		createIndexTicketLogKind,
		createIndexTicketLogDeletedAt,
		createIndexTicketLogTicketIDKind,
	},
	// V16 — rebuild sessions with UNIQUE name while preserving existing TEXT ids.
	{
		createTableSessionsNew,
		`INSERT INTO sessions_new SELECT id, role, name, created_at, last_active, expired_at FROM sessions`,
		`DROP INDEX idx_sessions_expired_at`,
		`DROP TABLE sessions`,
		`ALTER TABLE sessions_new RENAME TO sessions`,
		createIndexSessionsExpiredAt,
	},
	// V17 — rebuild ticket_usage: session_id -> session_name.
	{
		`CREATE TEMP TABLE verify_v17_counts AS SELECT COUNT(*) AS source_count FROM ticket_usage`,
		createTableTicketUsageV17,
		createIndexTicketUsageNewTicketIDDeletedAt,
		`INSERT INTO ticket_usage_new
         (id, ticket_id, session_name, tokens, tools, duration_ms, agent, label, created_at, deleted_at)
     SELECT
          id, ticket_id, session_id, tokens, tools, duration_ms, agent, label, created_at, deleted_at
     FROM ticket_usage`,
		`DROP INDEX idx_ticket_usage_new_ticket_id_deleted_at`,
		`DROP INDEX idx_ticket_usage_ticket_id_deleted_at`,
		`DROP TABLE ticket_usage`,
		`ALTER TABLE ticket_usage_new RENAME TO ticket_usage`,
		createIndexTicketUsageTicketIDDeletedAt,
	},
	// V18 — rebuild project_context: session_id -> session_name.
	{
		`CREATE TEMP TABLE verify_v18_counts AS SELECT COUNT(*) AS source_count FROM project_context`,
		createTableProjectContextV18,
		createIndexProjectContextNewDeletedAt,
		`INSERT INTO project_context_new
         (id, title, body, session_name, created_at, updated_at, deleted_at)
     SELECT
          id, title, body, session_id, created_at, updated_at, deleted_at
     FROM project_context`,
		`DROP INDEX idx_project_context_new_deleted_at`,
		`DROP INDEX idx_project_context_deleted_at`,
		`DROP TABLE project_context`,
		`ALTER TABLE project_context_new RENAME TO project_context`,
		createIndexProjectContextDeletedAt,
	},
	// V19 — add forced boolean column to ticket_log.
	// ALTER TABLE ADD COLUMN with NOT NULL DEFAULT 0 is valid in SQLite without a rebuild.
	// All existing rows silently get forced = 0.
	{
		`ALTER TABLE ticket_log ADD COLUMN forced INTEGER NOT NULL DEFAULT 0`,
	},
	// V20 — add orchestrator as built-in role.
	// Widens base_role CHECK to include 'orchestrator' via table rebuild (SQLite cannot ALTER CHECK).
	{
		`CREATE TABLE roles_new (
        name       TEXT PRIMARY KEY,
        base_role  TEXT NOT NULL CHECK (base_role IN ('architect', 'implementer', 'monitor', 'orchestrator')),
        is_builtin INTEGER NOT NULL DEFAULT 0,
        created_at DATETIME NOT NULL DEFAULT (datetime('now'))
    )`,
		`INSERT INTO roles_new SELECT name, base_role, is_builtin, created_at FROM roles`,
		`DROP TABLE roles`,
		`ALTER TABLE roles_new RENAME TO roles`,
		`INSERT OR IGNORE INTO roles (name, base_role, is_builtin) VALUES ('orchestrator', 'orchestrator', 1)`,
	},
	// V21 — who a context entry is for: 'all' or 'architect'.
	{
		`ALTER TABLE project_context ADD COLUMN audience TEXT NOT NULL DEFAULT 'all'`,
	},
	// V22 — what a usage entry cost. NULL means not known.
	{
		`ALTER TABLE ticket_usage ADD COLUMN model TEXT`,
		`ALTER TABLE ticket_usage ADD COLUMN turns INTEGER`,
		`ALTER TABLE ticket_usage ADD COLUMN input_tokens INTEGER`,
		`ALTER TABLE ticket_usage ADD COLUMN output_tokens INTEGER`,
		`ALTER TABLE ticket_usage ADD COLUMN done_for TEXT`,
	},
	// V23 — remove the orchestrator role. Its sessions are ended first, while the
	// role rows still say which they are. Matching base_role spares a custom role
	// of that name. The CHECK stays wide, which avoids another table rebuild.
	{
		`UPDATE sessions SET expired_at = datetime('now')
		 WHERE expired_at IS NULL
		   AND role IN (SELECT name FROM roles WHERE base_role = 'orchestrator')`,
		`DELETE FROM roles WHERE base_role = 'orchestrator'`,
	},
}

// verifyV8Backfill asserts that the number of rows inserted into ticket_usage
// matches the number of source rows in ticket_log with kind='usage'.
// It is package-level (not a closure) so that migration tests can call it directly.
func verifyV8Backfill(tx *sql.Tx) error {
	var sourceCount, backfilledCount int
	if err := tx.QueryRow(
		`SELECT COUNT(*) FROM ticket_log WHERE kind='usage' AND deleted_at IS NULL`,
	).Scan(&sourceCount); err != nil {
		return fmt.Errorf("migrate: V8 verify: source count: %w", err)
	}
	if err := tx.QueryRow(
		`SELECT COUNT(*) FROM ticket_usage`,
	).Scan(&backfilledCount); err != nil {
		return fmt.Errorf("migrate: V8 verify: backfill count: %w", err)
	}
	if backfilledCount != sourceCount {
		return fmt.Errorf(
			"migrate: V8 backfill count mismatch: source=%d backfilled=%d",
			sourceCount, backfilledCount,
		)
	}
	return nil
}

// verifyV10Backfill asserts that the number of rows copied into ticket_log_new
// matches the total row count in ticket_log (all rows, including deleted ones).
// It is package-level (not a closure) so that migration tests can call it directly.
func verifyV10Backfill(tx *sql.Tx) error {
	var sourceCount, newCount int
	if err := tx.QueryRow(
		`SELECT COUNT(*) FROM ticket_log`,
	).Scan(&sourceCount); err != nil {
		return fmt.Errorf("migrate: V10 verify: source count: %w", err)
	}
	if err := tx.QueryRow(
		`SELECT COUNT(*) FROM ticket_log_new`,
	).Scan(&newCount); err != nil {
		return fmt.Errorf("migrate: V10 verify: new count: %w", err)
	}
	if newCount != sourceCount {
		return fmt.Errorf(
			"migrate: V10 backfill count mismatch: source=%d new=%d",
			sourceCount, newCount,
		)
	}
	return nil
}

// verifyV12Backfill asserts that the number of rows copied into ticket_dependencies_new
// matches the total row count in ticket_dependencies (all rows).
// It is package-level (not a closure) so that migration tests can call it directly.
func verifyV12Backfill(tx *sql.Tx) error {
	var sourceCount, newCount int
	if err := tx.QueryRow(
		`SELECT COUNT(*) FROM ticket_dependencies`,
	).Scan(&sourceCount); err != nil {
		return fmt.Errorf("migrate: V12 verify: source count: %w", err)
	}
	if err := tx.QueryRow(
		`SELECT COUNT(*) FROM ticket_dependencies_new`,
	).Scan(&newCount); err != nil {
		return fmt.Errorf("migrate: V12 verify: new count: %w", err)
	}
	if newCount != sourceCount {
		return fmt.Errorf(
			"migrate: V12 backfill count mismatch: source=%d new=%d",
			sourceCount, newCount,
		)
	}
	return nil
}

func verifyV16Backfill(tx *sql.Tx) error {
	var sourceCount, newCount int
	if err := tx.QueryRow(`SELECT source_count FROM verify_v16_counts`).Scan(&sourceCount); err != nil {
		return fmt.Errorf("migrate: V16 verify: source count: %w", err)
	}
	if err := tx.QueryRow(`SELECT COUNT(*) FROM ticket_log`).Scan(&newCount); err != nil {
		return fmt.Errorf("migrate: V16 verify: new count: %w", err)
	}
	if newCount != sourceCount {
		return fmt.Errorf("migrate: V16 backfill count mismatch: source=%d new=%d", sourceCount, newCount)
	}
	return nil
}

func verifyV17Backfill(tx *sql.Tx) error {
	var sourceCount, newCount int
	if err := tx.QueryRow(`SELECT source_count FROM verify_v17_counts`).Scan(&sourceCount); err != nil {
		return fmt.Errorf("migrate: V17 verify: source count: %w", err)
	}
	if err := tx.QueryRow(`SELECT COUNT(*) FROM ticket_usage`).Scan(&newCount); err != nil {
		return fmt.Errorf("migrate: V17 verify: new count: %w", err)
	}
	if newCount != sourceCount {
		return fmt.Errorf("migrate: V17 backfill count mismatch: source=%d new=%d", sourceCount, newCount)
	}
	return nil
}

func verifyV18Backfill(tx *sql.Tx) error {
	var sourceCount, newCount int
	if err := tx.QueryRow(`SELECT source_count FROM verify_v18_counts`).Scan(&sourceCount); err != nil {
		return fmt.Errorf("migrate: V18 verify: source count: %w", err)
	}
	if err := tx.QueryRow(`SELECT COUNT(*) FROM project_context`).Scan(&newCount); err != nil {
		return fmt.Errorf("migrate: V18 verify: new count: %w", err)
	}
	if newCount != sourceCount {
		return fmt.Errorf("migrate: V18 backfill count mismatch: source=%d new=%d", sourceCount, newCount)
	}
	return nil
}

// columnExists reports whether the named column is present in the given table.
// It queries PRAGMA table_info inside the provided transaction so it is
// visible within an in-progress migration.
func columnExists(tx *sql.Tx, table, column string) (bool, error) {
	rows, err := tx.Query(fmt.Sprintf(`PRAGMA table_info(%s)`, table))
	if err != nil {
		return false, fmt.Errorf("columnExists: PRAGMA table_info(%s): %w", table, err)
	}
	defer rows.Close()
	for rows.Next() {
		var cid int
		var name, colType string
		var notNull int
		var dfltValue any
		var pk int
		if err := rows.Scan(&cid, &name, &colType, &notNull, &dfltValue, &pk); err != nil {
			return false, fmt.Errorf("columnExists: scan: %w", err)
		}
		if name == column {
			return true, nil
		}
	}
	return false, rows.Err()
}

// schemaVersion reads the stored version without writing; a missing table or row
// means 0. A version this binary does not know is an error.
func schemaVersion(q interface {
	QueryRow(string, ...any) *sql.Row
}) (int, error) {
	var tables, version int
	if err := q.QueryRow(`SELECT COUNT(*) FROM sqlite_master WHERE type = 'table' AND name = 'schema_version'`).Scan(&tables); err != nil {
		return 0, fmt.Errorf("find schema_version: %w", err)
	}
	if tables == 0 {
		return 0, nil
	}
	err := q.QueryRow(`SELECT version FROM schema_version LIMIT 1`).Scan(&version)
	if err != nil && err != sql.ErrNoRows {
		return 0, fmt.Errorf("read schema_version: %w", err)
	}
	if version > len(migrations) {
		return 0, fmt.Errorf("the database was made by a newer tkt (schema version %d, this tkt knows %d): update tkt", version, len(migrations))
	}
	return version, nil
}

// backup copies the database at path to <path>.v<version>.bak, unless that copy exists.
func backup(db *sql.DB, projectRoot, path string, version int) error {
	dest := fmt.Sprintf("%s.v%d.bak", path, version)
	if _, err := os.Stat(dest); !errors.Is(err, fs.ErrNotExist) {
		return err
	}
	// Written under a temporary name, so that a broken copy never has the final one.
	tmp := dest + ".tmp"
	if err := os.Remove(tmp); err != nil && !errors.Is(err, fs.ErrNotExist) {
		return err
	}
	// VACUUM INTO accepts an empty file, so the copy is never readable by others.
	f, err := os.OpenFile(tmp, os.O_CREATE|os.O_EXCL, 0o600)
	if err != nil {
		return err
	}
	if err := f.Close(); err != nil {
		return err
	}
	if _, err := db.Exec(`VACUUM INTO ?`, tmp); err != nil {
		_ = os.Remove(tmp)
		return err
	}
	if err := os.Rename(tmp, dest); err != nil {
		return err
	}
	rel, err := filepath.Rel(projectRoot, dest)
	if err != nil {
		return err
	}
	fmt.Fprintf(os.Stderr, "tkt: database copied to %s before the upgrade\n", rel)
	return nil
}

// migrate applies the pending migrations in one transaction, after copying a
// database that is already in use. It is only called from Open.
func migrate(db *sql.DB, projectRoot string) error {
	current, err := schemaVersion(db)
	if err != nil || current == len(migrations) {
		return err
	}

	// A second pool whose transactions take the write lock at BEGIN: only one
	// program migrates, the others wait and then find the work done.
	path := project.DBPath(projectRoot)
	writer, err := sql.Open("sqlite", dsn(path)+"&_pragma=foreign_keys(1)&_txlock=immediate")
	if err != nil {
		return fmt.Errorf("migrate: sql.Open: %w", err)
	}
	defer writer.Close()
	tx, err := writer.Begin()
	if err != nil {
		return fmt.Errorf("migrate: begin: %w", wrapSQLiteError(err))
	}
	defer func() { _ = tx.Rollback() }() // no-op after Commit

	if current, err = schemaVersion(tx); err != nil || current == len(migrations) {
		return err
	}
	// db is another connection: it still reads the old state while tx holds the lock.
	if current > 0 {
		if err := backup(db, projectRoot, path, current); err != nil {
			return fmt.Errorf("migrate: copy before upgrade: %w", err)
		}
	}

	if _, err := tx.Exec(`CREATE TABLE IF NOT EXISTS schema_version (version INTEGER NOT NULL)`); err != nil {
		return fmt.Errorf("migrate: create schema_version: %w", err)
	}

	// Apply each migration whose 1-based index exceeds the current version.
	for i, stmts := range migrations {
		targetVersion := i + 1
		if targetVersion <= current {
			continue // already applied
		}

		if targetVersion == 19 {
			exists, err := columnExists(tx, "ticket_log", "forced")
			if err != nil {
				return fmt.Errorf("migrate: V19 columnExists check: %w", err)
			}
			if exists {
				continue // the column was added outside of the migration system
			}
		}

		for _, stmt := range stmts {
			if _, err := tx.Exec(stmt); err != nil {
				return fmt.Errorf("migrate: V%d statement failed: %w", targetVersion, err)
			}
		}

		if targetVersion == 8 {
			if err := verifyV8Backfill(tx); err != nil {
				return err
			}
			// After verifyV8Backfill passes, check for corrupt rows.
			var zeroTokens int
			_ = tx.QueryRow(`SELECT COUNT(*) FROM ticket_usage WHERE tokens = 0`).Scan(&zeroTokens)
			if zeroTokens > 0 {
				fmt.Fprintf(os.Stderr, "tkt: warning: V8 backfill: %d ticket_usage rows have tokens=0 (malformed source data)\n", zeroTokens)
			}
		}

		if targetVersion == 10 {
			if err := verifyV10Backfill(tx); err != nil {
				return err
			}
		}

		if targetVersion == 12 {
			if err := verifyV12Backfill(tx); err != nil {
				return err
			}
		}

		if targetVersion == 15 {
			if err := verifyV16Backfill(tx); err != nil {
				return err
			}
		}

		if targetVersion == 17 {
			if err := verifyV17Backfill(tx); err != nil {
				return err
			}
		}

		if targetVersion == 18 {
			if err := verifyV18Backfill(tx); err != nil {
				return err
			}
		}

	}

	// Keep exactly one row in schema_version using delete-then-insert.
	if _, err := tx.Exec(`DELETE FROM schema_version`); err != nil {
		return fmt.Errorf("migrate: clear schema_version: %w", err)
	}
	if _, err := tx.Exec(`INSERT INTO schema_version (version) VALUES (?)`, len(migrations)); err != nil {
		return fmt.Errorf("migrate: write schema_version: %w", err)
	}
	if err := tx.Commit(); err != nil {
		return fmt.Errorf("migrate: commit: %w", err)
	}
	return nil
}
