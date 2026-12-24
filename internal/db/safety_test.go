package db

import (
	"bytes"
	"database/sql"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
)

const oldVersion = 5

// oldProject creates a project whose database holds rows at schema version oldVersion.
func oldProject(t *testing.T) (root, path string) {
	t.Helper()
	root = t.TempDir()
	if err := os.Mkdir(filepath.Join(root, ".tkt"), 0o755); err != nil {
		t.Fatal(err)
	}
	path = filepath.Join(root, ".tkt", "db.sqlite")

	stmts := []string{`PRAGMA journal_mode=WAL`, `CREATE TABLE schema_version (version INTEGER NOT NULL)`}
	for _, m := range migrations[:oldVersion] {
		stmts = append(stmts, m...)
	}
	stmts = append(stmts,
		fmt.Sprintf(`INSERT INTO schema_version VALUES (%d)`, oldVersion),
		`INSERT INTO sessions (id, role, name) VALUES ('s1', 'architect', 'alice')`,
		`INSERT INTO tickets (title, created_by) VALUES ('one', 's1'), ('two', 's1')`,
		`INSERT INTO ticket_log (ticket_id, session_id, kind, body) VALUES (1, 's1', 'message', 'hello')`,
		`INSERT INTO ticket_dependencies (ticket_id, depends_on) VALUES (2, 1)`,
	)
	old := openRaw(t, path)
	defer old.Close()
	for _, s := range stmts {
		if _, err := old.Exec(s); err != nil {
			t.Fatalf("%s: %v", s, err)
		}
	}
	return root, path
}

func openRaw(t *testing.T, path string) *sql.DB {
	t.Helper()
	d, err := sql.Open("sqlite", path)
	if err != nil {
		t.Fatal(err)
	}
	return d
}

func checkDB(t *testing.T, path string, version int) {
	t.Helper()
	d := openRaw(t, path)
	defer d.Close()
	for query, want := range map[string]int{
		`SELECT version FROM schema_version`:       version,
		`SELECT COUNT(*) FROM sessions`:            1,
		`SELECT COUNT(*) FROM tickets`:             2,
		`SELECT COUNT(*) FROM ticket_log`:          1,
		`SELECT COUNT(*) FROM ticket_dependencies`: 1,
	} {
		var got int
		if err := d.QueryRow(query).Scan(&got); err != nil || got != want {
			t.Errorf("%s: %s = %d, %v; want %d", filepath.Base(path), query, got, err, want)
		}
	}
}

func TestOpenCopiesOldDatabaseOnce(t *testing.T) {
	for _, tc := range []struct {
		name    string
		openers int
	}{
		{"one opener", 1},
		{"simultaneous openers", 8},
	} {
		t.Run(tc.name, func(t *testing.T) {
			root, path := oldProject(t)
			var wg sync.WaitGroup
			for range tc.openers {
				wg.Go(func() {
					d, err := Open(root)
					if err != nil {
						t.Error(err)
						return
					}
					d.Close()
				})
			}
			wg.Wait()

			backupPath := fmt.Sprintf("%s.v%d.bak", path, oldVersion)
			checkDB(t, path, len(migrations))
			checkDB(t, backupPath, oldVersion)
			info, err := os.Stat(backupPath)
			if err != nil || info.Mode().Perm() != 0o600 {
				t.Fatalf("copy: %v, %v", info, err)
			}

			d, err := Open(root)
			if err != nil {
				t.Fatal(err)
			}
			d.Close()
			files, err := filepath.Glob(path + ".*")
			if err != nil || len(files) != 1 {
				t.Errorf("copies after second open = %v, %v", files, err)
			}
		})
	}
}

func TestOpenNewProjectMakesNoCopy(t *testing.T) {
	root, d := setupDBWithRoot(t)
	d.Close()
	files, err := filepath.Glob(filepath.Join(root, ".tkt", "*.bak"))
	if err != nil || len(files) != 0 {
		t.Errorf("copies = %v, %v", files, err)
	}
}

func TestOpenRefusesNewerDatabase(t *testing.T) {
	root, path := oldProject(t)
	d := openRaw(t, path)
	if _, err := d.Exec(`UPDATE schema_version SET version = ?`, len(migrations)+1); err != nil {
		t.Fatal(err)
	}
	d.Close()
	if err := os.Chmod(path, 0o644); err != nil {
		t.Fatal(err)
	}
	before, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}

	if d, err := Open(root); err == nil {
		d.Close()
		t.Fatal("Open accepted a newer database")
	} else if !strings.Contains(err.Error(), "newer tkt") {
		t.Errorf("error = %v", err)
	}

	after, err := os.ReadFile(path)
	if err != nil || !bytes.Equal(before, after) {
		t.Errorf("file changed (%v)", err)
	}
	if info, err := os.Stat(path); err != nil || info.Mode().Perm() != 0o644 {
		t.Errorf("mode changed: %v, %v", info, err)
	}
}
