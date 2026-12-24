package side

import (
	"fmt"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"testing"

	"github.com/zalshy/tkt/internal/db"
)

func TestLoadCmds(t *testing.T) {
	root := t.TempDir()
	if err := os.Mkdir(filepath.Join(root, ".tkt"), 0o755); err != nil {
		t.Fatal(err)
	}
	database, err := db.Open(root)
	if err != nil {
		t.Fatal(err)
	}
	defer database.Close()
	for _, q := range []string{
		`INSERT INTO sessions (id, role, name, created_at, expired_at) VALUES
			('a', 'architect', 'arch-1', datetime('now', '-2 minutes'), NULL),
			('i', 'implementer', 'impl-1', datetime('now', '-1 minutes'), NULL),
			('e', 'implementer', 'ended-1', datetime('now'), datetime('now'))`,
		`INSERT INTO tickets (title, status, main_type, attention_level, created_by, created_at) VALUES
			('t', 'TODO', 'feature', 0, 'arch-1', datetime('now', '-60 minutes')),
			('t', 'IN_PROGRESS', '', 30, 'arch-1', datetime('now', '-50 minutes')),
			('t', 'DONE', 'feature', 70, 'arch-1', datetime('now', '-40 minutes')),
			('t', 'VERIFIED', 'bugfix', 10, 'arch-1', datetime('now', '-30 minutes')),
			('t', 'CANCELED', 'feature', 0, 'arch-1', datetime('now', '-5 hours')),
			('t', 'ARCHIVED', 'feature', 0, 'arch-1', datetime('now', '-5 hours'))`,
		`INSERT INTO ticket_log (ticket_id, session_name, kind, body, from_state, to_state, created_at) VALUES
			(3, 'impl-1', 'transition', 'n', 'IN_PROGRESS', 'DONE', datetime('now', '-10 minutes')),
			(4, 'arch-1', 'transition', 'n', 'DONE', 'VERIFIED', datetime('now', '-3 hours')),
			(2, 'impl-1', 'message', 'n', NULL, NULL, datetime('now'))`,
		`INSERT INTO ticket_usage (ticket_id, session_name, tokens, agent) VALUES
			(1, 's', 100, 'architect'), (3, 's', 200, 'implementer'), (4, 's', 5, 'other'),
			(5, 's', 1000, 'implementer'), (6, 's', 1000, 'architect')`,
	} {
		if _, err := database.Exec(q); err != nil {
			t.Fatal(err)
		}
	}

	stats := loadStatsCmd(database, 1)().(statsLoadedMsg).data
	for name, c := range map[string]struct{ got, want map[string]int }{
		"status":    {stats.byStatus, map[string]int{"TODO": 1, "IN_PROGRESS": 1, "DONE": 1, "VERIFIED": 1}},
		"attention": {stats.byAttention, map[string]int{"unset": 1, "low": 1, "medium": 1, "critical": 1}},
		"type":      {stats.byMainType, map[string]int{"feature": 2, "bugfix": 1, "(none)": 1}},
	} {
		if !maps.Equal(c.got, c.want) {
			t.Errorf("by %s: %v, want %v", name, c.got, c.want)
		}
	}

	var sessions []string
	for _, e := range loadSessionsCmd(database, 1)().(sessionsLoadedMsg).events {
		sessions = append(sessions, e.name+" "+e.role)
	}
	if want := []string{"impl-1 implementer", "arch-1 architect"}; !slices.Equal(sessions, want) {
		t.Errorf("sessions %v, want %v", sessions, want)
	}

	if got, want := loadTokenBurnCmd(database, 1)().(tokenBurnLoadedMsg).data, (tokenBurnData{total: 305, arch: 100, impl: 200}); got != want {
		t.Errorf("tokens %+v, want %+v", got, want)
	}

	var feed []string
	for _, e := range loadFeedCmd(database, 1)().(feedLoadedMsg).entries {
		feed = append(feed, fmt.Sprintf("#%d %s", e.ticketID, e.toState))
	}
	// Newest first: a change, the four creations, an older change, then the two
	// creations that may share a timestamp.
	want := []string{"#3 DONE", "#4 TODO", "#3 TODO", "#2 TODO", "#1 TODO", "#4 VERIFIED"}
	if len(feed) != 8 || !slices.Equal(feed[:6], want) {
		t.Errorf("feed %v, want 8 entries starting with %v", feed, want)
	}

	// Only the transition of the last two hours is in the sparkline.
	total := 0
	for _, n := range loadSparklineCmd(database, 1)().(sparklineLoadedMsg).data.buckets {
		total += n
	}
	if total != 1 {
		t.Errorf("sparkline counts %d transitions, want 1", total)
	}

	// A failed read sends an empty result.
	database.Close()
	if got := loadStatsCmd(database, 1)().(statsLoadedMsg).data; got.byStatus != nil {
		t.Errorf("stats after a failed read: %+v", got)
	}
	if got := loadSessionsCmd(database, 1)().(sessionsLoadedMsg).events; got != nil {
		t.Errorf("sessions after a failed read: %v", got)
	}
	if got := loadTokenBurnCmd(database, 1)().(tokenBurnLoadedMsg).data; got != (tokenBurnData{}) {
		t.Errorf("tokens after a failed read: %+v", got)
	}
	if got := loadFeedCmd(database, 1)().(feedLoadedMsg).entries; got != nil {
		t.Errorf("feed after a failed read: %v", got)
	}
	if got := loadSparklineCmd(database, 1)().(sparklineLoadedMsg).data.buckets; len(got) != sparklineBuckets {
		t.Errorf("sparkline after a failed read has %d buckets, want %d", len(got), sparklineBuckets)
	}
}
