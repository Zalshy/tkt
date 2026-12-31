package board

import (
	"errors"
	"fmt"
	"slices"
	"strings"
	"testing"
	"time"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/x/ansi"
	"github.com/zalshy/tkt/internal/config"
	"github.com/zalshy/tkt/internal/models"
)

func render(w, h int, msg loadedMsg) string {
	var m tea.Model = New(nil, &config.ProjectConfig{})
	m, _ = m.Update(tea.WindowSizeMsg{Width: w, Height: h})
	m, _ = m.Update(msg)
	return ansi.Strip(m.View())
}

func busy() Data {
	long := "Replace the whole checkout with one that remembers the cart 漢字漢字漢字漢字漢字"
	d := Data{TokensToday: 1_200_000}
	for i := range 6 {
		d.Architects = append(d.Architects, Architect{Name: fmt.Sprintf("architect-with-a-long-name-%d", i), Tickets: 2, ToReview: 1, Tokens: 9000})
	}
	for i := range 12 {
		t := Ticket{ID: int64(i + 1), Title: long, Tier: "critical", Architect: "architect-web", Implementer: "implementer-with-a-long-name", ImplementerTokens: 5000}
		t.Status = models.StatusInProgress
		d.Work = append(d.Work, t)
		t.ID, t.Status, t.VerifiedBy = t.ID+100, models.StatusVerified, "architect-web"
		d.Verified = append(d.Verified, t)
		t.ID, t.Status = t.ID+100, models.StatusTodo
		d.Queue = append(d.Queue, t)
	}
	d.Review = []Ticket{
		{ID: 39, Title: "Validate postal codes", Status: models.StatusDone, Architect: "architect-web", InStep: time.Minute},
		{ID: 40, Title: long, Status: models.StatusDone, Architect: "architect-web", InStep: time.Hour},
	}
	d.Log = []Event{{Session: "implementer-with-a-long-name", TicketID: 1, Title: long, To: models.StatusTodo}}
	return d
}

func TestView(t *testing.T) {
	tests := []struct {
		name string
		w, h int
		msg  loadedMsg
		want []string
	}{
		{"full at 120", 120, 40, loadedMsg{data: busy()}, []string{"+11 MORE", "+4 MORE", "NO AGENT", "…", "#40 AWAITS REVIEW"}},
		{"full at 180", 180, 50, loadedMsg{data: busy()}, []string{"█ #10 ", "+7 MORE", "+2 MORE"}},
		{"full at 240", 240, 60, loadedMsg{data: busy()}, []string{"TKT // BOARD", "Q QUIT"}},
		{"empty project", 180, 50, loadedMsg{}, []string{"0 WAITING", "NOTHING NEEDS ATTENTION"}},
		{"load failed", 180, 50, loadedMsg{err: errors.New("database is locked")}, []string{"LOAD FAILED: DATABASE IS LOCKED"}},
		{"compact 90x22", 90, 22, loadedMsg{data: busy()}, []string{"TKT // BOARD", "#40 ", " MORE", "+4 MORE", "12 IN QUEUE"}},
		{"compact 90x22, empty", 90, 22, loadedMsg{}, []string{"TKT // BOARD", "0 IN QUEUE"}},
		{"compact 90x24", 90, 24, loadedMsg{data: busy()}, []string{"TKT // BOARD", "#40 ", " MORE", "+4 MORE", "12 IN QUEUE"}},
		{"compact 90x24, empty", 90, 24, loadedMsg{}, []string{"TKT // BOARD", "0 IN QUEUE"}},
		{"compact 119x39", 119, 39, loadedMsg{data: busy()}, []string{"TKT // BOARD", "#40 ", " MORE", "+3 MORE", "12 IN QUEUE"}},
		{"compact 119x39, empty", 119, 39, loadedMsg{}, []string{"TKT // BOARD", "0 IN QUEUE"}},
		{"compact 120x33", 120, 33, loadedMsg{data: busy()}, []string{"TKT // BOARD", "#40 ", " MORE", "+3 MORE", "12 IN QUEUE"}},
		{"compact 120x33, empty", 120, 33, loadedMsg{}, []string{"TKT // BOARD", "0 IN QUEUE"}},
		{"columns", 100, 18, loadedMsg{data: busy()}, []string{" x6 ", "#40 AWAITS REVIEW", "12 IN QUEUE", "+9 MORE"}},
		{"columns, empty", 100, 18, loadedMsg{}, []string{"NO ARCHITECT", "0 IN QUEUE"}},
		{"corner", 60, 18, loadedMsg{data: busy()}, []string{" x6 ", "TODO 12", "#40 ", "#12 "}},
		{"corner, empty", 60, 18, loadedMsg{}, []string{"NO ARCHITECT", "VERIFIED 0"}},
		{"small corner", 40, 9, loadedMsg{data: busy()}, []string{" x6 ", "OK 12", "#40 ", "+9 MORE"}},
		{"small corner, empty", 40, 9, loadedMsg{}, []string{"NO ARCHITECT", "OK 0"}},
		{"tiny", 30, 5, loadedMsg{data: busy()}, []string{" x6", "#40 ", "+12 MORE"}},
		{"tiny, empty", 30, 5, loadedMsg{}, []string{"NO ARCHITECT"}},
		{"tiny, load failed", 30, 5, loadedMsg{err: errors.New("database is locked")}, []string{"LOAD FAILED"}},
		{"smallest drawn", 20, 3, loadedMsg{data: busy()}, []string{"+14 MORE"}},
		{"smallest drawn, empty", 20, 3, loadedMsg{}, []string{"NO ARCHITECT"}},
		{"one cell", 1, 1, loadedMsg{data: busy()}, nil},
		{"one cell, empty", 1, 1, loadedMsg{}, nil},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			view := render(tt.w, tt.h, tt.msg)
			for _, want := range tt.want {
				if !strings.Contains(view, want) {
					t.Errorf("no %q in\n%s", want, view)
				}
			}
			lines := strings.Split(view, "\n")
			if len(lines) > tt.h {
				t.Errorf("%d lines in %d rows", len(lines), tt.h)
			}
			for _, line := range lines {
				if got := ansi.StringWidth(line); got > tt.w {
					t.Errorf("line is %d wide: %q", got, line)
				}
			}
		})
	}
}

// The queue must not take the room of a box when the window grows.
func TestViewCompactKeepsBoxes(t *testing.T) {
	d := Data{Queue: []Ticket{{ID: 4, Status: models.StatusTodo}}}
	for i := range 3 {
		d.Work = append(d.Work, Ticket{ID: int64(i + 1), Status: models.StatusInProgress})
	}
	for h := 28; h <= 39; h++ {
		if view := render(100, h, loadedMsg{data: d}); strings.Count(view, "CODING") != 3 {
			t.Errorf("not three boxes at height %d:\n%s", h, view)
		}
	}
}

func TestViewSingleArchitect(t *testing.T) {
	d := Data{Architects: []Architect{{Name: "architect-web"}}}
	if view := render(60, 18, loadedMsg{data: d}); !strings.Contains(view, "ARCHITECT-WEB ") || strings.Contains(view, "x1") {
		t.Errorf("one architect is shown without a count:\n%s", view)
	}
}

func TestColorsStay(t *testing.T) {
	history := []string{
		`INSERT INTO tickets (id, title, status, created_by, created_at) VALUES (1, 'Add a cart', 'TODO', 'gone', '2030-05-10 07:00:00')`,
		`INSERT INTO ticket_log (ticket_id, session_name, kind, body, from_state, to_state, created_at) VALUES
			(1, 'arch-old', 'message', 'hi', NULL, NULL, '2030-05-10 07:30:00'),
			(1, 'impl-2', 'transition', 'started by boss', 'TODO', 'PLANNING', '2030-05-10 09:30:00'),
			(1, 'impl-1', 'message', 'hi', NULL, NULL, '2030-05-10 09:40:00')`,
	}
	colors := func(queries ...string) map[string]string {
		d := load(t, append(history, queries...)...)
		return assignColors(d)
	}
	before := colors()
	for _, name := range []string{"arch-1", "arch-2", "arch-old", "impl-1", "impl-2", "gone", "boss"} {
		if !slices.Contains(agentColors, before[name]) {
			t.Errorf("%s has colour %q", name, before[name])
		}
	}

	tests := []struct{ name, query string }{
		{"a ticket moves", `INSERT INTO ticket_log (ticket_id, session_name, kind, body, from_state, to_state, created_at)
			VALUES (1, 'impl-1', 'transition', '', 'TODO', 'DONE', '2030-05-10 11:00:00')`},
		{"an agent joins", `INSERT INTO ticket_log (ticket_id, session_name, kind, body, created_at)
			VALUES (1, 'impl-3', 'message', 'hi', '2030-05-10 11:00:00')`},
		{"ended sessions are deleted", `DELETE FROM sessions WHERE expired_at IS NOT NULL`},
	}
	for _, tt := range tests {
		after := colors(tt.query)
		for name, color := range before {
			if after[name] != color {
				t.Errorf("%s: %s changes from %s to %s", tt.name, name, color, after[name])
			}
		}
	}
}

func TestAssignColors(t *testing.T) {
	var names []string
	for i := range 30 {
		names = append(names, fmt.Sprintf("impl-%d", i))
	}
	tests := []struct {
		architects, distinct int // the last distinct names differ from each other and the architects
	}{
		{0, 10}, {1, 9}, {3, 7}, {5, 5}, {6, 4},
	}
	for _, tt := range tests {
		var architects []Architect
		for i := range tt.architects {
			architects = append(architects, Architect{Name: fmt.Sprintf("arch-%d", i)})
		}
		colors := assignColors(Data{Architects: architects, Names: names})
		seen := map[string]bool{}
		for i, a := range architects {
			if colors[a.Name] != agentColors[i] {
				t.Errorf("%d architects: %s is %s", tt.architects, a.Name, colors[a.Name])
			}
			// With fewer than five colours left, the others use all of them.
			seen[colors[a.Name]] = tt.architects <= 5
		}
		for _, name := range names[len(names)-tt.distinct:] {
			if seen[colors[name]] {
				t.Errorf("%d architects: %s repeats %s", tt.architects, name, colors[name])
			}
			seen[colors[name]] = true
		}
	}
}

func TestProgressShown(t *testing.T) {
	tests := []struct {
		name          string
		ticket        Ticket
		want          string
		bar           bool // the moving one
		lanesShowNews bool
	}{
		{"silent", Ticket{InStep: 12 * time.Minute}, "NO NEWS 12M", false, true},
		{"comment", Ticket{Comment: "tests pass", CommentAge: 3 * time.Minute}, "TESTS PASS", false, true},
		{"sent back", Ticket{SentBack: 1}, "SENT BACK", false, true},
		{"sent back twice", Ticket{SentBack: 2}, "SENT BACK 2", false, true},
		{"sent back, then a comment", Ticket{SentBack: 2, Comment: "fixed", CommentAge: 3 * time.Minute}, "↩2 3M", false, true},
		{"planning", Ticket{Status: models.StatusPlanning}, "PLANNING", true, false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			tk := tt.ticket
			tk.ID, tk.Title, tk.Architect, tk.Implementer = 1, "work", "arch-1", "impl-1"
			if tk.Status == "" {
				tk.Status = models.StatusInProgress
			}
			d := Data{Architects: []Architect{{Name: "arch-1"}}, Work: []Ticket{tk}}
			// full, compact, columns and list
			for _, size := range [][2]int{{180, 50}, {90, 24}, {100, 18}, {60, 18}} {
				view := render(size[0], size[1], loadedMsg{data: d})
				if tt.want != "PLANNING" && !strings.Contains(view, tt.want) {
					t.Errorf("board %v: no %q in\n%s", size, tt.want, view)
				}
				if got := strings.Contains(view, "▊▊"); tt.bar && size[0] > 100 && !got || !tt.bar && got {
					t.Errorf("board %v: bar = %v in\n%s", size, got, view)
				}
			}
			lanes := strings.Join(renderLanes(150, 30, d), "\n")
			if tt.lanesShowNews && !strings.Contains(lanes, tt.want) || strings.Contains(lanes, "▊▊") != tt.bar {
				t.Errorf("lanes: want %q, bar %v in\n%s", tt.want, tt.bar, lanes)
			}
		})
	}
}

func TestBlockedShownInNext(t *testing.T) {
	tests := []struct {
		name string
		on   []int64
		want bool
	}{
		{"blocked", []int64{7}, true},
		{"unblocked", nil, false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			d := crew()
			d.Queue = []Ticket{{ID: 9, Title: "queued", Status: models.StatusTodo, BlockedBy: tt.on}}
			view := strings.Join(renderLanes(150, 60, d), "\n")
			if !strings.Contains(view, "QUEUED") || strings.Contains(view, "BLOCKED BY #7") != tt.want {
				t.Errorf("blocked mark wanted %v in\n%s", tt.want, view)
			}
		})
	}
}
