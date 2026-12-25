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

// history is a ticket whose steps of the given minutes follow each other up to
// now, or up to ago minutes before it if it is verified.
func history(id int64, status models.Status, arch, impl, title string, ago int, steps ...any) Ticket {
	t := Ticket{ID: id, Title: title, Status: status, Architect: arch, Implementer: impl,
		ImplementerTokens: 40_000, InStep: time.Duration(ago) * time.Minute}
	end := now.Add(-time.Duration(ago) * time.Minute)
	if status != models.StatusVerified {
		end = now
	}
	for i := len(steps) - 2; i >= 0; i -= 2 {
		d := time.Duration(steps[i+1].(int)) * time.Minute
		t.Steps = slices.Insert(t.Steps, 0, Step{steps[i].(models.Status), end.Add(-d), end})
		if status != models.StatusVerified && i == len(steps)-2 {
			t.InStep = d
		}
		end = end.Add(-d)
	}
	return t
}

const (
	planning = models.StatusPlanning
	working  = models.StatusInProgress
	done     = models.StatusDone
	verified = models.StatusVerified
)

// day has two architects and a verified ticket.
func day() Data {
	return Data{
		Architects: []Architect{{Name: "architect-opus"}, {Name: "architect-pay"}},
		Work: []Ticket{
			history(41, working, "architect-opus", "impl-41", "Pagination for the order list", 0, working, 12),
			history(42, working, "architect-opus", "impl-42", "Fix session timeout", 0, working, 26),
			history(48, planning, "architect-opus", "impl-42", "Replace the old cart API", 0, planning, 19),
		},
		Review:   []Ticket{history(39, done, "architect-opus", "impl-39", "Validate postal codes", 0, working, 22, done, 18)},
		Verified: []Ticket{history(37, verified, "architect-pay", "impl-37", "Email receipts", 7, planning, 6, working, 35, done, 6)},
	}
}

// with is day whose first ticket has other steps.
func with(steps ...any) Data {
	d := day()
	d.Work[0] = history(41, working, "architect-opus", "impl-41", "Pagination for the order list", 0, steps...)
	return d
}

// extra is day with n more tickets at work.
func extra(n int) Data {
	d := day()
	for i := range n {
		d.Work = append(d.Work, history(int64(60+i), working, "architect-opus", fmt.Sprint("impl-", 60+i), "More work", 0, working, 5))
	}
	return d
}

func timelineAt(d Data, err error) tea.Model {
	var m tea.Model = NewTimeline(nil, &config.ProjectConfig{})
	m, _ = m.Update(frameMsg(now))
	m, _ = m.Update(loadedMsg{data: d, err: err})
	return m
}

func TestTimeline(t *testing.T) {
	loose := day()
	loose.Work[0].Implementer = ""
	tests := []struct {
		name      string
		w, h      int
		data      Data
		err       error
		want, not []string
	}{
		{name: "full", w: 90, h: 24, data: day(),
			want: []string{"TKT // TIMELINE", "-10M", "-60M", "NOW", "█ ARCHITECT-PAY", "└─ IMPL-39", "40K TOKENS", "#48 REPLACE THE OLD CART API", " PLAN ", " REVIEW ", "PLANNING", "▲ 18M", "7M AGO", "0 IN QUEUE"},
			not:  []string{"◂", "MORE"}},
		{name: "strip", w: 100, h: 12, data: day(),
			want: []string{" TICKETS ", "-20M", "#41 PAGINATION FOR THE ORDE…", "└ ╎ #48", "▲ 18M", "7M AGO"},
			not:  []string{"-10M", "ARCHITECT", "MORE"}},
		{name: "corner", w: 60, h: 18, data: day(),
			want: []string{" IMPL-42  #42 FIX", " IMPL-42  #48 REPLACE", "#37 EMAIL RECEIPTS", " WORK ", "-40M"},
			not:  []string{"TKT", "AGO"}},
		{name: "flat", w: 40, h: 9, data: day(),
			want: []string{"OK 17", "-30M", "IMPL-42 #42", "└ #48", "▲ 18M", "IMPL-37 #37"},
			not:  []string{"PAGINATION", "WORK ▊"}},
		{name: "tiny", w: 30, h: 5, data: day(),
			want: []string{"ARCHITECT-OPUS x2", "#39", "#48", "▲ 18M"},
			not:  []string{"#37", "MORE"}},
		{name: "strip when the tree does not fit", w: 90, h: 24, data: extra(4),
			want: []string{" TICKETS "}, not: []string{"ARCHITECT-"}},
		{name: "flat when the titles do not fit", w: 60, h: 12, data: day(), want: []string{"IMPL-42 #42"}, not: []string{"SESSION"}},

		{name: "sent back", w: 120, h: 28, data: with(working, 20, done, 15, working, 15),
			want: []string{" WORK ", " REVIEW ▊"}},
		{name: "one hour", w: 90, h: 24, data: with(working, 60), want: []string{"-10M"}, not: []string{"◂", "-2H"}},
		{name: "two hours", w: 90, h: 24, data: with(working, 61), want: []string{"-1H", "-2H"}, not: []string{"-10M", "◂"}},
		{name: "four hours", w: 90, h: 24, data: with(working, 180), want: []string{"-4H"}},
		{name: "eight hours", w: 90, h: 24, data: with(working, 300), want: []string{"-8H"}},
		{name: "a day", w: 90, h: 24, data: with(working, 600), want: []string{"-24H", "-4H"}, not: []string{"◂"}},
		{name: "cut at the left edge", w: 90, h: 24, data: with(working, 2000), want: []string{"-24H", "◂"}},
		{name: "short running step", w: 40, h: 9, data: with(working, 600, done, 1), want: []string{"-24H"}},
		{name: "verified before the screen", w: 90, h: 24,
			data: Data{Verified: []Ticket{history(37, verified, "architect-pay", "impl-37", "Old", 90, working, 5)}},
			not:  []string{"#37"}},

		{name: "no agent, full", w: 90, h: 24, data: loose, want: []string{"├─────────────────"}, not: []string{"IMPL-41"}},
		{name: "no agent, strip", w: 100, h: 12, data: loose, want: []string{"#41 "}, not: []string{"IMPL-41"}},

		{name: "many, strip", w: 100, h: 16, data: extra(10), want: []string{"#39 ", "+2 MORE"}, not: []string{"#37"}},
		{name: "many, flat", w: 60, h: 12, data: extra(9), want: []string{"#39", "+4 MORE"}},
		{name: "many, small flat", w: 40, h: 9, data: extra(9), want: []string{"#39", "+7 MORE"}},
		{name: "many, tiny", w: 30, h: 5, data: extra(9), want: []string{"#39", "+10 MORE"}},

		{name: "empty, full", w: 90, h: 24, want: []string{"NOW", "-60M", "NOTHING NEEDS ATTENTION"}},
		{name: "empty, corner", w: 60, h: 18, want: []string{"NOW"}},
		{name: "empty, tiny", w: 30, h: 5, want: []string{"NO ARCHITECT"}},

		{name: "error, full", w: 90, h: 24, data: day(), err: errors.New("locked"), want: []string{"LOAD FAILED: LOCKED"}},
		{name: "error, strip", w: 100, h: 12, data: day(), err: errors.New("locked"), want: []string{"LOAD FAILED: LOCKED"}},
		{name: "error, corner", w: 60, h: 18, data: day(), err: errors.New("locked"), want: []string{"LOAD FAILED: LOCKED"}},
		{name: "error, flat", w: 40, h: 9, data: day(), err: errors.New("locked"), want: []string{"LOAD FAILED: LOCKED"}},
		{name: "error, tiny", w: 30, h: 2, data: day(), err: errors.New("locked"), want: []string{"LOAD FAILED: LOCKED"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			d := tt.data
			for i := range 17 - len(d.Verified) {
				if tt.name == "flat" { // as many as the drawing counts
					d.Verified = append(d.Verified, Ticket{ID: int64(i), Status: verified, InStep: 48 * time.Hour})
				}
			}
			m, _ := timelineAt(d, tt.err).Update(tea.WindowSizeMsg{Width: tt.w, Height: tt.h})
			lines := strings.Split(ansi.Strip(m.View()), "\n")
			if len(lines) != tt.h || slices.ContainsFunc(lines, func(l string) bool { return ansi.StringWidth(l) > tt.w }) {
				t.Errorf("does not fit %d x %d", tt.w, tt.h)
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

// No size from 1x1 may panic.
func TestTimelineSizes(t *testing.T) {
	old := with(working, 2000)
	for name, d := range map[string]Data{"empty": {}, "day": day(), "extra": extra(9), "old": old} {
		loaded := timelineAt(d, nil)
		for w := 1; w <= 110; w++ {
			t.Run(fmt.Sprint(name, " ", w), func(t *testing.T) {
				t.Parallel()
				for h := 1; h <= 26; h++ {
					m, _ := loaded.Update(tea.WindowSizeMsg{Width: w, Height: h})
					m.View()
				}
			})
		}
	}
}
