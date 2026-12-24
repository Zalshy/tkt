package kanban

import (
	"os"
	"path/filepath"
	"slices"
	"testing"

	"github.com/zalshy/tkt/internal/db"
)

func TestLoadCmd(t *testing.T) {
	root := t.TempDir()
	if err := os.Mkdir(filepath.Join(root, ".tkt"), 0o755); err != nil {
		t.Fatal(err)
	}
	database, err := db.Open(root)
	if err != nil {
		t.Fatal(err)
	}
	defer database.Close()
	if _, err := database.Exec(`INSERT INTO tickets (title, status, created_by) VALUES
		('t', 'TODO', 's'), ('t', 'CANCELED', 's'), ('t', 'VERIFIED', 's')`); err != nil {
		t.Fatal(err)
	}

	msg, ok := LoadCmd(database, 7)().(BoardLoadedMsg)
	if !ok || msg.Err != nil || msg.Epoch != 7 {
		t.Fatalf("LoadCmd sent %#v", msg)
	}
	var ids []int64
	for _, tk := range msg.Tickets {
		ids = append(ids, tk.ID)
	}
	slices.Sort(ids)
	if want := []int64{1, 3}; !slices.Equal(ids, want) {
		t.Errorf("loaded tickets %v, want %v", ids, want)
	}
}
