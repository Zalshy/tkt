package tui

import (
	"maps"
	"os"
	"path/filepath"
	"slices"
	"testing"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/zalshy/tkt/internal/config"
	"github.com/zalshy/tkt/internal/db"
	"github.com/zalshy/tkt/internal/models"
	"github.com/zalshy/tkt/internal/tui/kanban"
)

// X archives the VERIFIED tickets beyond the keep window, and only after a confirmation.
func TestRootModel_BulkArchive(t *testing.T) {
	const todo, done, verified, archived = models.StatusTodo, models.StatusDone, models.StatusVerified, models.StatusArchived
	// The keep window goes by updated_at, so ages do not follow the ids.
	seed := []struct {
		status models.Status
		age    string
	}{
		{verified, "-1 days"},
		{verified, "-4 days"},
		{verified, "-2 days"},
		{verified, "-3 days"},
		{todo, "-8 days"},
		{done, "-9 days"},
	}
	untouched := map[int64]models.Status{1: verified, 2: verified, 3: verified, 4: verified, 5: todo, 6: done}

	tests := []struct {
		answer     string
		want       map[int64]models.Status
		wantLogged []int64
	}{
		{"n", untouched, nil},
		{"y", map[int64]models.Status{1: verified, 2: archived, 3: verified, 4: archived, 5: todo, 6: done}, []int64{2, 4}},
	}
	for _, tc := range tests {
		t.Run(tc.answer, func(t *testing.T) {
			root := t.TempDir()
			if err := os.Mkdir(filepath.Join(root, ".tkt"), 0o755); err != nil {
				t.Fatal(err)
			}
			database, err := db.Open(root)
			if err != nil {
				t.Fatal(err)
			}
			defer database.Close()

			sess := &models.Session{ID: "arch-1", Name: "arch-1", Role: models.RoleArchitect}
			if _, err := database.Exec(`INSERT INTO sessions (id, role, name) VALUES ('arch-1', 'architect', 'arch-1')`); err != nil {
				t.Fatal(err)
			}
			for _, s := range seed {
				if _, err := database.Exec(
					`INSERT INTO tickets (title, status, created_by, updated_at) VALUES ('t', ?, 'arch-1', datetime('now', ?))`,
					s.status, s.age,
				); err != nil {
					t.Fatal(err)
				}
			}
			statuses := func() map[int64]models.Status {
				rows, err := database.Query(`SELECT id, status FROM tickets`)
				if err != nil {
					t.Fatal(err)
				}
				defer rows.Close()
				got := map[int64]models.Status{}
				for rows.Next() {
					var id int64
					var status models.Status
					if err := rows.Scan(&id, &status); err != nil {
						t.Fatal(err)
					}
					got[id] = status
				}
				return got
			}

			var model tea.Model = NewRootModel(database, &config.ProjectConfig{ArchiveKeep: 2}, root, sess)
			press := func(key string) {
				var cmd tea.Cmd
				model, cmd = model.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune(key)})
				if cmd != nil {
					cmd()
				}
			}
			model, _ = model.Update(kanban.LoadCmd(database, 0)())

			press("X")
			if got := statuses(); !maps.Equal(got, untouched) {
				t.Fatalf("after X without an answer: %v, want %v", got, untouched)
			}
			press(tc.answer)
			if got := statuses(); !maps.Equal(got, tc.want) {
				t.Errorf("after %s: %v, want %v", tc.answer, got, tc.want)
			}

			rows, err := database.Query(`SELECT ticket_id FROM ticket_log WHERE kind = 'transition' AND to_state = 'ARCHIVED' ORDER BY ticket_id`)
			if err != nil {
				t.Fatal(err)
			}
			defer rows.Close()
			var logged []int64
			for rows.Next() {
				var id int64
				if err := rows.Scan(&id); err != nil {
					t.Fatal(err)
				}
				logged = append(logged, id)
			}
			if !slices.Equal(logged, tc.wantLogged) {
				t.Errorf("logged transitions for %v, want %v", logged, tc.wantLogged)
			}
		})
	}
}
