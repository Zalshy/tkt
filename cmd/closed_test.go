package cmd

import (
	"bytes"
	"fmt"
	"strings"
	"testing"

	"github.com/zalshy/tkt/internal/db"
)

// seedDeps creates a project where the last ticket, a TODO, depends on one ticket per status.
func seedDeps(t *testing.T, statuses ...string) (dir, id string) {
	t.Helper()
	dir = t.TempDir()
	if err := runInitInDir(t, dir); err != nil {
		t.Fatalf("init: %v", err)
	}
	seedSessionWithRole(t, dir, "s1", "architect")
	var deps []string
	for _, s := range statuses {
		deps = append(deps, seedTicketWithStatus(t, dir, "dep", s))
	}
	id = seedTicketWithStatus(t, dir, "next", "TODO")
	database, err := db.Open(dir)
	if err != nil {
		t.Fatal(err)
	}
	defer database.Close()
	for _, d := range deps {
		if _, err := database.Exec(`INSERT INTO ticket_dependencies (ticket_id, depends_on) VALUES (?, ?)`, id, d); err != nil {
			t.Fatal(err)
		}
	}
	return dir, id
}

func TestDependencyBlocksWhileOpen(t *testing.T) {
	tests := []struct {
		statuses []string
		blocks   bool
		mark     string // shown by `show` for a closed dependency
	}{
		{statuses: []string{"TODO"}, blocks: true},
		{statuses: []string{"PLANNING"}, blocks: true},
		{statuses: []string{"IN_PROGRESS"}, blocks: true},
		{statuses: []string{"DONE"}, blocks: true},
		{statuses: []string{"VERIFIED"}, mark: "✓"},
		{statuses: []string{"CANCELED"}, mark: "✕"},
		{statuses: []string{"ARCHIVED"}, mark: "✓"},
		{statuses: []string{"CANCELED", "TODO"}, blocks: true},
	}
	for _, tc := range tests {
		t.Run(strings.Join(tc.statuses, "+"), func(t *testing.T) {
			dir, id := seedDeps(t, tc.statuses...)

			ready, err := runListInDir(t, dir, func() { listReady = true })
			if err != nil {
				t.Fatal(err)
			}
			if got := !strings.Contains(ready, "next"); got != tc.blocks {
				t.Errorf("list --ready blocks = %v:\n%s", got, ready)
			}

			batch, err := runBatchInDir(t, dir, 10)
			if err != nil {
				t.Fatal(err)
			}
			if got := strings.Contains(batch, "Phase 2"); got != tc.blocks {
				t.Errorf("batch blocks = %v:\n%s", got, batch)
			}

			show, err := runShowInDir(t, dir, []string{id})
			if err != nil {
				t.Fatal(err)
			}
			if got := strings.Contains(show, "← blocking"); got != tc.blocks {
				t.Errorf("show blocks = %v:\n%s", got, show)
			}
			if tc.mark != "" && !strings.Contains(show, tc.mark) {
				t.Errorf("show lacks %q:\n%s", tc.mark, show)
			}

			var stderr bytes.Buffer
			startCmd.SetErr(&stderr)
			defer startCmd.SetErr(nil)
			if _, err := runFresh(t, dir, startCmd, []string{id}); err != nil {
				t.Fatal(err)
			}
			if got := strings.Contains(stderr.String(), "unresolved"); got != tc.blocks {
				t.Errorf("start warns = %v: %s", got, stderr.String())
			}
		})
	}
}

func TestCancelListsOpenDependents(t *testing.T) {
	tests := []struct {
		name, setup string // SQL run before canceling #1; #2 depends on #1
		want        string
	}{
		{name: "open", want: "#1 is canceled. Check that these still make sense without it: #2\n"},
		{name: "two, not the indirect one", setup: `INSERT INTO tickets (title, description, status, created_by) VALUES ('b', '', 'DONE', 's1'), ('c', '', 'TODO', 's1'); INSERT INTO ticket_dependencies (ticket_id, depends_on) VALUES (3, 1), (4, 2)`, want: "without it: #2, #3\n"},
		{name: "closed", setup: `UPDATE tickets SET status = 'VERIFIED' WHERE id = 2`},
		{name: "deleted", setup: `UPDATE tickets SET deleted_at = datetime('now') WHERE id = 2`},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			dir, _ := seedDeps(t, "TODO")
			database, err := db.Open(dir)
			if err != nil {
				t.Fatal(err)
			}
			defer database.Close()
			if _, err := database.Exec(tc.setup); err != nil {
				t.Fatal(err)
			}
			out, err := runAdvanceInDir(t, dir, []string{"1"}, func() { advanceTo, advanceNote = "CANCELED", "out of scope" })
			if err != nil {
				t.Fatal(err)
			}
			if tc.want == "" && strings.Contains(out, "is canceled") || !strings.Contains(out, tc.want) {
				t.Errorf("want %q in:\n%s", tc.want, out)
			}
		})
	}
}

func TestAdvanceWarnsUnresolvedUnlessClosed(t *testing.T) {
	tests := []struct {
		from, to string
		warns    bool
	}{
		{from: "TODO", to: "CANCELED"},
		{from: "DONE", to: "VERIFIED"},
		{from: "DONE", to: "IN_PROGRESS", warns: true},
	}
	for _, tc := range tests {
		t.Run(tc.to, func(t *testing.T) {
			dir, id := seedDeps(t, "TODO")
			database, err := db.Open(dir)
			if err != nil {
				t.Fatal(err)
			}
			defer database.Close()
			if _, err := database.Exec(`UPDATE tickets SET status = ? WHERE id = ?`, tc.from, id); err != nil {
				t.Fatal(err)
			}
			out, err := runAdvanceInDir(t, dir, []string{id}, func() { advanceTo, advanceNote, advanceForce = tc.to, "note", true })
			if err != nil {
				t.Fatal(err)
			}
			if got := strings.Contains(out, "unresolved"); got != tc.warns || !strings.Contains(out, "→ "+tc.to) {
				t.Errorf("warns = %v:\n%s", got, out)
			}
		})
	}
}

func TestReopenedTicketBlocksAgain(t *testing.T) {
	dir, _ := seedDeps(t, "CANCELED")
	if _, err := runAdvanceInDir(t, dir, []string{"1"}, func() { advanceTo, advanceNote = "TODO", "reopen" }); err != nil {
		t.Fatal(err)
	}
	ready, err := runListInDir(t, dir, func() { listReady = true })
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(ready, "next") {
		t.Errorf("reopened dependency does not block:\n%s", ready)
	}
}

func TestArchive(t *testing.T) {
	tests := []struct {
		status string
		ok     bool
	}{
		{"CANCELED", true}, {"VERIFIED", true}, {"TODO", false}, {"DONE", false}, {"ARCHIVED", false},
	}
	for _, tc := range tests {
		t.Run(tc.status, func(t *testing.T) {
			dir := t.TempDir()
			if err := runInitInDir(t, dir); err != nil {
				t.Fatalf("init: %v", err)
			}
			seedSessionWithRole(t, dir, "s1", "implementer")
			id := seedTicketWithStatus(t, dir, "Work", tc.status)
			out, err := runFresh(t, dir, archiveCmd, []string{id})
			want := fmt.Sprintf("#%s  %s → ARCHIVED\n", id, tc.status)
			if (err == nil) != tc.ok || tc.ok && out != want {
				t.Errorf("out %q, err %v", out, err)
			}
		})
	}
}
