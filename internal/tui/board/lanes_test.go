package board

import (
	"fmt"
	"strings"
	"testing"
	"time"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/x/ansi"
	"github.com/zalshy/tkt/internal/config"
	"github.com/zalshy/tkt/internal/models"
)

func renderLanes(w, h int, d Data) []string {
	var m tea.Model = NewLanes(nil, &config.ProjectConfig{})
	m, _ = m.Update(tea.WindowSizeMsg{Width: w, Height: h})
	m, _ = m.Update(loadedMsg{data: d})
	return strings.Split(ansi.Strip(m.View()), "\n")
}

// crew has two architects; the younger one only has a verified ticket.
func crew() Data {
	t := func(id int64, status models.Status, arch, impl, title string) Ticket {
		return Ticket{ID: id, Title: title, Status: status, Architect: arch, Implementer: impl,
			InStep: time.Minute, InWork: 22 * time.Minute, InReview: 6 * time.Minute}
	}
	return Data{
		Architects: []Architect{{Name: "arch-1"}, {Name: "arch-2"}, {Name: "arch-idle"}},
		Work: []Ticket{
			t(2, models.StatusInProgress, "arch-1", "impl-b", "second"),
			t(4, models.StatusPlanning, "arch-1", "impl-b", "fourth"),
			t(5, models.StatusInProgress, "arch-1", "impl-a", "fifth"),
		},
		Review: []Ticket{t(1, models.StatusDone, "arch-1", "impl-c", "first")},
		Verified: []Ticket{
			t(3, models.StatusVerified, "arch-2", "impl-d", "third"),
			t(6, models.StatusVerified, "arch-1", "impl-e", "sixth"),
		},
	}
}

// many has more tickets than rows, with long names and titles.
func many() Data {
	d := busy()
	for i := range 30 {
		d.Work = append(d.Work, Ticket{ID: int64(500 + i), Title: d.Work[0].Title, Status: models.StatusInProgress,
			Architect: fmt.Sprint("architect-with-a-long-name-", i%3)})
	}
	return d
}

// named has one-line agents, with a name that fits beside its tokens and one
// that only fits without them.
func named() Data {
	d := many()
	d.Review[0].Implementer, d.Review[0].ImplementerTokens = "impl-41", 110_000
	d.Review[1].Implementer, d.Review[1].ImplementerTokens = "impl-123456", 80_000
	return d
}

// at returns the row and column of the first s, or -1.
func at(lines []string, s string) (row, col int) {
	for row, line := range lines {
		if before, _, ok := strings.Cut(line, s); ok {
			return row, ansi.StringWidth(before)
		}
	}
	return -1, -1
}

func TestLanesPlaces(t *testing.T) {
	lines := renderLanes(90, 24, crew())
	tests := []struct {
		text     string
		row, col int
	}{
		// Agents from left to right, then by ticket; boxes are four rows.
		{" #2 ", 2, 44}, {" #4 ", 6, 44}, {" #5 ", 10, 44},
		{" #1 ", 14, 52}, // review is in the middle
		{" #3 ", 18, 61}, // verified is right
		{" IMPL-B ", 4, 25}, {" IMPL-A ", 10, 25}, {" IMPL-C ", 14, 25}, {" IMPL-D ", 18, 25},
		{" ARCH-1 ", 8, 2}, {" ARCH-2 ", 18, 2},
		{"ARCH-IDLE", -1, -1},
		{"SIXTH", -1, -1}, // no room below
		{" 22M ", 15, 43},
	}
	for _, tt := range tests {
		if row, col := at(lines, tt.text); row != tt.row || col != tt.col {
			t.Errorf("%q at %d,%d, want %d,%d", tt.text, row, col, tt.row, tt.col)
		}
	}
}

func TestLanesView(t *testing.T) {
	loose := crew()
	loose.Work[2].Implementer = ""
	tests := []struct {
		name      string
		w, h      int
		data      Data
		want, not []string
	}{
		{"90x24", 90, 24, crew(), []string{"2 TICKETS", "3 AGENTS", "1 TO REVIEW", "▲ ARCH-1 TO VERIFY", "PLANNING", "REVIEW 6M", "#1 AWAITS REVIEW", "0 IN QUEUE"}, []string{"#6"}},
		{"older verified", 120, 28, crew(), []string{"IMPL-E", "#6 SIXTH"}, []string{"MORE"}},
		{"no agent", 90, 24, loose, []string{"2 AGENTS", " #5 "}, []string{"IMPL-A"}},
		{"one line each", 90, 24, func() Data { d := crew(); d.Work = append(d.Work, d.Work...); return d }(), []string{"█ #2 SECOND", "█ #3 THIRD", "▲ 1M"}, []string{"MORE"}},
		{"many, 90x24", 90, 24, many(), []string{"#39 ", "#40 ", "MORE"}, []string{"#101 "}},
		{"many, 120x28", 120, 28, many(), []string{"#39 ", "#40 ", "MORE"}, nil},
		{"many, 180x50", 180, 50, many(), []string{"#39 ", "#40 ", "MORE"}, nil},
		{"agent names", 90, 24, named(), []string{"█IMPL-41 110K", "█IMPL-123456 "}, []string{"80K"}},
		{"empty", 90, 24, Data{}, []string{"TKT // LANES", "NOTHING NEEDS ATTENTION"}, []string{"MORE"}},
		{"too narrow", 89, 40, crew(), []string{"WINDOW TOO SMALL", "90 X 24"}, []string{"#1"}},
		{"too low", 200, 23, crew(), []string{"WINDOW TOO SMALL"}, []string{"#1"}},
		{"one cell", 1, 1, many(), nil, nil},
		{"nothing", 0, 0, many(), nil, nil},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			lines := renderLanes(tt.w, tt.h, tt.data)
			if len(lines) != max(tt.h, 1) {
				t.Errorf("%d lines, want %d", len(lines), tt.h)
			}
			for _, line := range lines {
				if ansi.StringWidth(line) > tt.w {
					t.Errorf("line wider than %d: %q", tt.w, line)
				}
			}
			view := strings.Join(lines, "\n")
			for _, s := range tt.want {
				if !strings.Contains(view, s) {
					t.Errorf("no %q in\n%s", s, view)
				}
			}
			for _, s := range tt.not {
				if strings.Contains(view, s) {
					t.Errorf("unwanted %q in\n%s", s, view)
				}
			}
		})
	}
}
