package board

import (
	"database/sql"
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"testing"
	"time"

	"github.com/zalshy/tkt/internal/db"
)

var now = time.Date(2030, 5, 10, 12, 0, 0, 0, time.UTC)

// load runs Load on a new database holding the rows that queries insert.
func load(t *testing.T, queries ...string) Data {
	t.Helper()
	root := t.TempDir()
	if err := os.Mkdir(filepath.Join(root, ".tkt"), 0o755); err != nil {
		t.Fatal(err)
	}
	database, err := db.Open(root)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { database.Close() })
	exec(t, database, `INSERT INTO sessions (id, role, name, created_at, last_active, expired_at) VALUES
		('a', 'architect', 'arch-1', '2030-05-10 08:00:00', '2030-05-10 11:00:00', NULL),
		('b', 'architect', 'arch-2', '2030-05-10 09:00:00', '2030-05-10 11:30:00', NULL),
		('c', 'architect', 'arch-old', '2030-05-10 07:00:00', '2030-05-10 07:00:00', '2030-05-10 08:00:00'),
		('i', 'implementer', 'impl-1', '2030-05-10 09:00:00', '2030-05-10 09:00:00', NULL),
		('j', 'implementer', 'impl-2', '2030-05-10 09:00:00', '2030-05-10 09:00:00', '2030-05-10 10:00:00')`)
	for _, q := range queries {
		exec(t, database, q)
	}
	d, err := Load(database, now)
	if err != nil {
		t.Fatal(err)
	}
	return d
}

func exec(t *testing.T, database *sql.DB, q string) {
	t.Helper()
	if _, err := database.Exec(q); err != nil {
		t.Fatal(err)
	}
}

func TestLoadArchitectAndImplementer(t *testing.T) {
	d := load(t,
		`INSERT INTO tickets (id, title, status, created_by) VALUES
			(1, 'started', 'PLANNING', 'arch-old'),
			(2, 'planned and approved', 'IN_PROGRESS', 'arch-1'),
			(3, 'sent back', 'IN_PROGRESS', 'arch-1'),
			(4, 'never started', 'TODO', 'arch-old')`,
		`INSERT INTO ticket_log (ticket_id, session_name, kind, body, from_state, to_state) VALUES
			(1, 'impl-1', 'transition', 'started by arch-2', 'TODO', 'PLANNING'),
			(2, 'impl-2', 'transition', 'plan', 'TODO', 'PLANNING'),
			(2, 'arch-2', 'transition', 'approved', 'PLANNING', 'IN_PROGRESS'),
			(3, 'impl-1', 'transition', 'done', 'IN_PROGRESS', 'DONE'),
			(3, 'arch-2', 'transition', 'started by no one', 'DONE', 'IN_PROGRESS')`,
	)
	got := map[int64][2]string{}
	for _, tk := range slices.Concat(d.Queue, d.Work) {
		got[tk.ID] = [2]string{tk.Architect, tk.Implementer}
	}
	want := map[int64][2]string{
		1: {"arch-2", "impl-1"},
		2: {"arch-1", "impl-2"},
		3: {"arch-1", "impl-1"},
		4: {"arch-old", ""},
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("architect and implementer = %v, want %v", got, want)
	}
}

func TestLoadColumnsAndTimes(t *testing.T) {
	d := load(t,
		`INSERT INTO tickets (id, title, tier, status, created_by, created_at) VALUES
			(1, 'low', 'low', 'TODO', 'arch-1', '2030-05-10 09:00:00'),
			(2, 'standard', 'standard', 'TODO', 'arch-1', '2030-05-10 09:00:00'),
			(3, 'critical', 'critical', 'TODO', 'arch-1', '2030-05-10 09:00:00'),
			(4, 'work', 'standard', 'IN_PROGRESS', 'arch-1', '2030-05-10 09:00:00'),
			(5, 'review', 'standard', 'DONE', 'arch-1', '2030-05-10 09:00:00'),
			(6, 'verified first', 'standard', 'VERIFIED', 'arch-1', '2030-05-10 09:00:00'),
			(7, 'verified last', 'standard', 'VERIFIED', 'arch-1', '2030-05-10 09:00:00'),
			(8, 'canceled', 'standard', 'CANCELED', 'arch-1', '2030-05-10 09:00:00'),
			(9, 'archived', 'standard', 'ARCHIVED', 'arch-1', '2030-05-10 09:00:00')`,
		`INSERT INTO ticket_log (ticket_id, session_name, kind, body, from_state, to_state, created_at) VALUES
			(4, 'impl-1', 'transition', 'n', 'TODO', 'PLANNING', '2030-05-10 11:00:00'),
			(4, 'arch-1', 'transition', 'n', 'PLANNING', 'IN_PROGRESS', '2030-05-10 11:10:00'),
			(5, 'impl-1', 'transition', 'n', 'TODO', 'IN_PROGRESS', '2030-05-10 11:00:00'),
			(5, 'impl-1', 'transition', 'n', 'IN_PROGRESS', 'DONE', '2030-05-10 11:40:00'),
			(6, 'arch-1', 'transition', 'n', 'DONE', 'VERIFIED', '2030-05-10 10:00:00'),
			(7, 'impl-1', 'transition', 'n', 'TODO', 'IN_PROGRESS', '2030-05-10 10:00:00'),
			(7, 'impl-1', 'transition', 'n', 'IN_PROGRESS', 'DONE', '2030-05-10 10:30:00'),
			(7, 'arch-2', 'transition', 'n', 'DONE', 'VERIFIED', '2030-05-10 10:36:00')`,
	)
	for name, c := range map[string]struct {
		got  []Ticket
		want []int64
	}{
		"queue":    {d.Queue, []int64{3, 2, 1}},
		"work":     {d.Work, []int64{4}},
		"review":   {d.Review, []int64{5}},
		"verified": {d.Verified, []int64{7, 6}},
	} {
		var ids []int64
		for _, tk := range c.got {
			ids = append(ids, tk.ID)
		}
		if !slices.Equal(ids, c.want) {
			t.Fatalf("%s = %v, want %v", name, ids, c.want)
		}
	}

	const m = time.Minute
	for name, c := range map[string]struct {
		got                  Ticket
		inStep, work, review time.Duration
	}{
		"queue":    {d.Queue[0], 180 * m, 0, 0},
		"work":     {d.Work[0], 50 * m, 60 * m, 0},
		"review":   {d.Review[0], 20 * m, 40 * m, 20 * m},
		"verified": {d.Verified[0], 84 * m, 30 * m, 6 * m},
	} {
		if c.got.InStep != c.inStep || c.got.InWork != c.work || c.got.InReview != c.review {
			t.Errorf("%s: step, work, review = %v %v %v, want %v %v %v", name,
				c.got.InStep, c.got.InWork, c.got.InReview, c.inStep, c.work, c.review)
		}
	}
	if d.Verified[0].VerifiedBy != "arch-2" {
		t.Errorf("verified by %q", d.Verified[0].VerifiedBy)
	}
	wantArchitects := []Architect{
		{Name: "arch-1", Tickets: 5, ToReview: 1, LastActive: time.Date(2030, 5, 10, 11, 0, 0, 0, time.UTC)},
		{Name: "arch-2", LastActive: time.Date(2030, 5, 10, 11, 30, 0, 0, time.UTC)},
	}
	if !reflect.DeepEqual(d.Architects, wantArchitects) {
		t.Errorf("architects = %+v", d.Architects)
	}
	var log []int64
	for _, e := range d.Log {
		log = append(log, e.TicketID)
	}
	if !slices.Equal(log, []int64{5, 4, 4}) {
		t.Errorf("log = %v", log)
	}
}

func TestLoadTokens(t *testing.T) {
	d := load(t,
		`INSERT INTO tickets (id, title, status, created_by) VALUES
			(1, 'a', 'IN_PROGRESS', 'arch-1'),
			(2, 'b', 'VERIFIED', 'arch-1'),
			(3, 'c', 'CANCELED', 'arch-1')`,
		`INSERT INTO ticket_log (ticket_id, session_name, kind, body, from_state, to_state) VALUES
			(1, 'impl-1', 'transition', 'n', 'TODO', 'IN_PROGRESS'),
			(2, 'impl-1', 'transition', 'n', 'DONE', 'VERIFIED')`,
		`INSERT INTO ticket_usage (ticket_id, session_name, tokens, done_for, created_at) VALUES
			(1, 's', 1, NULL, '2030-05-10 01:00:00'),
			(2, 's', 20, 'implementer', '2030-05-09 23:00:00'),
			(1, 's', 300, 'architect', '2030-05-10 01:00:00'),
			(2, 's', 4000, 'architect', '2030-05-09 23:00:00'),
			(3, 's', 50000, 'architect', '2030-05-10 01:00:00')`,
	)
	if got := d.Work[0].ImplementerTokens; got != 21 {
		t.Errorf("implementer tokens = %d, want 21", got)
	}
	if got := d.Architects[0].Tokens; got != 4300 {
		t.Errorf("architect tokens = %d, want 4300", got)
	}
	if d.TokensToday != 301 {
		t.Errorf("tokens today = %d, want 301", d.TokensToday)
	}
}

func TestLoadSteps(t *testing.T) {
	d := load(t,
		`INSERT INTO tickets (id, title, status, created_by, created_at) VALUES
			(1, 'sent back', 'IN_PROGRESS', 'arch-1', '2030-05-10 09:00:00')`,
		`INSERT INTO ticket_log (ticket_id, session_name, kind, body, from_state, to_state, created_at) VALUES
			(1, 'impl-1', 'transition', 'n', 'TODO', 'PLANNING', '2030-05-10 11:00:00'),
			(1, 'arch-1', 'transition', 'n', 'PLANNING', 'IN_PROGRESS', '2030-05-10 11:10:00'),
			(1, 'impl-1', 'transition', 'n', 'IN_PROGRESS', 'DONE', '2030-05-10 11:30:00'),
			(1, 'arch-1', 'transition', 'n', 'DONE', 'IN_PROGRESS', '2030-05-10 11:45:00')`,
	)
	at := func(minute int) time.Time { return now.Add(time.Duration(minute-60) * time.Minute) }
	want := []Step{
		{"PLANNING", at(0), at(10)},
		{"IN_PROGRESS", at(10), at(30)},
		{"DONE", at(30), at(45)},
		{"IN_PROGRESS", at(45), at(60)},
	}
	got := d.Work[0]
	equal := slices.EqualFunc(got.Steps, want, func(a, b Step) bool {
		return a.State == b.State && a.Start.Equal(b.Start) && a.End.Equal(b.End)
	})
	if !equal || got.InWork != 45*time.Minute || got.InReview != 15*time.Minute {
		t.Errorf("steps = %v, work %v, review %v", got.Steps, got.InWork, got.InReview)
	}
}

func TestLoadImplementerAfterSessionsDeleted(t *testing.T) {
	rows := []string{
		`INSERT INTO sessions (id, role, name, created_at, last_active) VALUES
			('r', 'reviewer', 'rev-1', '2030-05-10 09:00:00', '2030-05-10 09:00:00')`,
		`INSERT INTO tickets (id, title, status, created_by) VALUES
			(1, 'verified', 'VERIFIED', 'arch-1'),
			(2, 'closed by the architect', 'DONE', 'arch-1')`,
		`INSERT INTO ticket_log (ticket_id, session_name, kind, body, from_state, to_state) VALUES
			(1, 'impl-1', 'transition', 'n', 'TODO', 'IN_PROGRESS'),
			(1, 'impl-1', 'transition', 'n', 'IN_PROGRESS', 'DONE'),
			(1, 'rev-1', 'transition', 'n', 'DONE', 'VERIFIED'),
			(2, 'arch-1', 'transition', 'n', 'IN_PROGRESS', 'DONE')`,
		`INSERT INTO ticket_usage (ticket_id, session_name, tokens, done_for, created_at) VALUES
			(1, 'impl-1', 20, 'implementer', '2030-05-10 09:00:00')`,
	}
	for _, tc := range []struct {
		name   string
		delete []string
	}{
		{"sessions kept", nil},
		{"sessions deleted", []string{`DELETE FROM sessions WHERE name IN ('impl-1', 'rev-1')`}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			d := load(t, slices.Concat(rows, tc.delete)...)
			got := map[int64]Ticket{}
			for _, tk := range slices.Concat(d.Review, d.Verified) {
				got[tk.ID] = tk
			}
			if tk := got[1]; tk.Implementer != "impl-1" || tk.ImplementerTokens != 20 {
				t.Errorf("ticket 1 implementer = %q with %d tokens, want impl-1 with 20", tk.Implementer, tk.ImplementerTokens)
			}
			if tk, ok := got[2]; !ok || tk.Implementer != "" {
				t.Errorf("ticket 2 found = %v, implementer = %q, want none", ok, tk.Implementer)
			}
		})
	}
}

func TestLoadProgress(t *testing.T) {
	const (
		approved = `(1, 'arch-1', 'transition', 'ok', 'PLANNING', 'IN_PROGRESS', '2030-05-10 10:00:00')`
		done     = `(1, 'impl-1', 'transition', 'done', 'IN_PROGRESS', 'DONE', '2030-05-10 10:30:00')`
		back     = `(1, 'arch-1', 'transition', 'no', 'DONE', 'IN_PROGRESS', '2030-05-10 11:00:00')`
		early    = `(1, 'impl-1', 'message', 'early', NULL, NULL, '2030-05-10 10:10:00')`
		late     = `(1, 'impl-1', 'message', 'two
lines', NULL, NULL, '2030-05-10 11:50:00')`
		boss = `(1, 'arch-1', 'message', 'hurry', NULL, NULL, '2030-05-10 11:55:00')`
	)
	tests := []struct {
		name     string
		rows     []string
		comment  string
		age      time.Duration
		sentBack int
	}{
		{name: "no comment", rows: []string{approved}},
		{name: "comment", rows: []string{approved, early, late}, comment: "two lines", age: 10 * time.Minute},
		{name: "comment from before a send-back", rows: []string{approved, early, done, back}, sentBack: 1},
		{name: "architect's comment", rows: []string{approved, early, boss}, comment: "early", age: 110 * time.Minute},
		{name: "sent back twice", rows: []string{approved, done, back, done, back}, sentBack: 2},
		{name: "sent back, then a comment", rows: []string{approved, done, back, late}, comment: "two lines", age: 10 * time.Minute, sentBack: 1},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			queries := []string{`INSERT INTO tickets (id, title, status, created_by) VALUES (1, 'work', 'IN_PROGRESS', 'arch-1')`}
			for _, row := range tt.rows {
				queries = append(queries, `INSERT INTO ticket_log (ticket_id, session_name, kind, body, from_state, to_state, created_at) VALUES `+row)
			}
			got := load(t, queries...).Work[0]
			if got.Comment != tt.comment || got.CommentAge != tt.age || got.SentBack != tt.sentBack {
				t.Errorf("comment %q aged %s, sent back %d; want %q, %s, %d",
					got.Comment, got.CommentAge, got.SentBack, tt.comment, tt.age, tt.sentBack)
			}
		})
	}
}

func TestLoadBlockedBy(t *testing.T) {
	tests := []struct {
		name, status string
		want         []int64
	}{
		{"todo", "TODO", []int64{1}},
		{"planning", "PLANNING", []int64{1}},
		{"in progress", "IN_PROGRESS", []int64{1}},
		{"done", "DONE", []int64{1}},
		{"verified", "VERIFIED", nil},
		{"canceled", "CANCELED", nil},
		{"archived", "ARCHIVED", nil},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			d := load(t,
				`INSERT INTO tickets (id, title, status, created_by) VALUES (1, 'first', '`+tt.status+`', 'arch-1'), (2, 'next', 'TODO', 'arch-1')`,
				`INSERT INTO ticket_dependencies (ticket_id, depends_on) VALUES (2, 1)`)
			next := d.Queue[len(d.Queue)-1] // a TODO dependency is queued before it
			if got := next.BlockedBy; !slices.Equal(got, tt.want) {
				t.Errorf("blocked by %v, want %v", got, tt.want)
			}
		})
	}
}
