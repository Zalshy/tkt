package cmd

import (
	"bytes"
	"os"
	"strings"
	"testing"

	"github.com/zalshy/tkt/internal/db"
)

func TestStart(t *testing.T) {
	tests := []struct {
		name         string
		role         string
		status       string
		tier         string
		setup        string // SQL run before start
		wantStatus   string
		want         string // part of the prompt
		wantErr      string
		wantWarning  string
		wantNoChange bool
	}{
		{name: "standard", wantStatus: "IN_PROGRESS", want: "You implement ticket #1"},
		{name: "low", tier: "low", wantStatus: "IN_PROGRESS", want: `--session impl-1 advance 1 --note`},
		{name: "milestones", wantStatus: "IN_PROGRESS", want: `--session impl-1 comment 1 "<one line>"`},
		{name: "critical", tier: "critical", wantStatus: "PLANNING", want: "--session impl-1 plan 1 --file"},
		{name: "planning again", status: "PLANNING", wantStatus: "PLANNING", want: "Write no code", wantNoChange: true},
		{name: "in progress again", status: "IN_PROGRESS", wantStatus: "IN_PROGRESS", want: "You implement", wantNoChange: true},
		{name: "expired session", setup: `INSERT INTO sessions (id, role, name, expired_at) VALUES ('old', 'implementer', 'impl-1', datetime('now'))`, wantStatus: "IN_PROGRESS", want: "impl-1"},
		{name: "open dependency", setup: `INSERT INTO tickets (title, description, status, tier, created_by) VALUES ('dep', '', 'TODO', 'low', 's1'); INSERT INTO ticket_dependencies (ticket_id, depends_on) VALUES (1, 2)`, wantStatus: "IN_PROGRESS", want: "impl-1", wantWarning: "#1 has 1 unresolved dependency: #2 TODO"},
		{name: "shared files", setup: `UPDATE tickets SET description = 'Files: cmd'; INSERT INTO tickets (title, description, status, tier, created_by) VALUES ('other', 'Files: cmd/x.go', 'DONE', 'low', 's1')`, wantStatus: "IN_PROGRESS", want: "impl-1", wantWarning: "#1 shares files with #2 (cmd)"},
		{name: "done", status: "DONE", wantStatus: "DONE", wantErr: "is DONE; only TODO", wantNoChange: true},
		{name: "implementer", role: "implementer", wantStatus: "TODO", wantErr: "needs an architect session", wantNoChange: true},
		{name: "name taken", setup: `INSERT INTO sessions (id, role, name) VALUES ('old', 'architect', 'impl-1')`, wantStatus: "TODO", wantErr: "already exists with role architect", wantNoChange: true},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if tc.role == "" {
				tc.role = "architect"
			}
			if tc.status == "" {
				tc.status = "TODO"
			}
			if tc.tier == "" {
				tc.tier = "standard"
			}
			dir := t.TempDir() + "/it's here"
			if err := os.Mkdir(dir, 0o755); err != nil {
				t.Fatal(err)
			}
			if err := runInitInDir(t, dir); err != nil {
				t.Fatalf("init: %v", err)
			}
			seedSessionWithRole(t, dir, "s1", tc.role)
			id := seedTicketWithStatus(t, dir, "Work", tc.status)
			database, err := db.Open(dir)
			if err != nil {
				t.Fatal(err)
			}
			defer database.Close()
			if _, err := database.Exec(`UPDATE tickets SET tier = ?`, tc.tier); err != nil {
				t.Fatal(err)
			}
			if _, err := database.Exec(tc.setup); err != nil {
				t.Fatal(err)
			}

			var stderr bytes.Buffer
			startCmd.SetErr(&stderr)
			defer startCmd.SetErr(nil)
			out, err := runFresh(t, dir, startCmd, []string{id})

			if tc.wantErr != "" {
				if err == nil || !strings.Contains(err.Error(), tc.wantErr) {
					t.Fatalf("error = %v, want %q", err, tc.wantErr)
				}
			} else {
				quoted := `--dir '` + strings.ReplaceAll(dir, "'", `'\''`) + `'`
				if err != nil || strings.Count(out, "\n") != 3 || !strings.Contains(out, tc.want) || !strings.Contains(out, quoted) {
					t.Fatalf("start = %q, %v; want three lines with %q and %q", out, err, tc.want, quoted)
				}
				if strings.Contains(out, " comment ") != (tc.wantStatus == "IN_PROGRESS") {
					t.Errorf("comment asked for in %s: %q", tc.wantStatus, out)
				}
			}
			if !strings.Contains(stderr.String(), tc.wantWarning) || (tc.wantWarning == "" && stderr.Len() > 0) {
				t.Errorf("stderr = %q, want %q", stderr.String(), tc.wantWarning)
			}

			var status string
			var changes int
			if err := database.QueryRow(`SELECT status, (SELECT COUNT(*) FROM ticket_log
				WHERE kind = 'transition' AND session_name = 'impl-1' AND body = 'started by ' || (SELECT name FROM sessions WHERE id = 's1'))
				FROM tickets WHERE id = ?`, id).Scan(&status, &changes); err != nil {
				t.Fatal(err)
			}
			wantChanges := 1
			if tc.wantNoChange {
				wantChanges = 0
			}
			if status != tc.wantStatus || changes != wantChanges {
				t.Errorf("status = %s, %d transitions; want %s, %d", status, changes, tc.wantStatus, wantChanges)
			}
			var active int
			if err := database.QueryRow(`SELECT COUNT(*) FROM sessions WHERE name = 'impl-1' AND role = 'implementer' AND expired_at IS NULL`).Scan(&active); err != nil {
				t.Fatal(err)
			}
			if (active == 1) != (tc.wantErr == "") {
				t.Errorf("active impl-1 sessions = %d", active)
			}
		})
	}
}
