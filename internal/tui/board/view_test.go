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

func TestAssignColors(t *testing.T) {
	// Two names with the same hash colour.
	seen := map[int]string{}
	var first, second string
	for i := 0; second == ""; i++ {
		name := fmt.Sprintf("impl-%02d", i)
		if other, ok := seen[hashColor(name)]; ok {
			first, second = other, name
		}
		seen[hashColor(name)] = name
	}
	next := agentColors[(hashColor(first)+1)%len(agentColors)]
	own := agentColors[hashColor(first)]
	var many []string
	for i := range 30 {
		many = append(many, fmt.Sprintf("impl-%d", i))
	}

	tests := []struct {
		name  string
		names []string
		want  map[string]string
	}{
		{"alone", []string{second}, map[string]string{second: own}},
		{"collision", []string{second, first, first}, map[string]string{first: own, second: next}},
		{"more names than colours", many, nil},
	}
	for _, tt := range tests {
		colors := assignColors(tt.names)
		for name, want := range tt.want {
			if colors[name] != want {
				t.Errorf("%s: %s is %s, want %s", tt.name, name, colors[name], want)
			}
		}
		for name, color := range colors {
			if color == green || color == amber || !slices.Contains(agentColors, color) {
				t.Errorf("%s: %s is %s", tt.name, name, color)
			}
		}
	}
}
