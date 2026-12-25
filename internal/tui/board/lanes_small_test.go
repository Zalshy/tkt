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

// shop has two architects, one of them with nothing but a verified ticket.
func shop() Data {
	t := func(id int64, status models.Status, arch, impl, title string) Ticket {
		return Ticket{ID: id, Title: title, Status: status, Architect: arch, Implementer: impl,
			ImplementerTokens: 40_000, InStep: time.Duration(id) * time.Minute, InWork: 22 * time.Minute}
	}
	d := Data{
		Architects: []Architect{{Name: "architect-opus"}, {Name: "architect-pay"}, {Name: "architect-idle", LastActive: time.Now()}},
		Work: []Ticket{
			t(41, models.StatusInProgress, "architect-opus", "impl-41", "Pagination for the order list"),
			t(42, models.StatusInProgress, "architect-opus", "impl-42", "Fix session timeout"),
			t(48, models.StatusPlanning, "architect-opus", "impl-42", "Replace the old cart API"),
		},
		Review:   []Ticket{t(39, models.StatusDone, "architect-opus", "impl-39", "Validate postal codes")},
		Verified: []Ticket{t(37, models.StatusVerified, "architect-pay", "impl-37", "Email receipts")},
	}
	for i := range 4 {
		d.Verified = append(d.Verified, t(int64(36-i), models.StatusVerified, "architect-opus", "impl-36", "Older"))
	}
	return d
}

func TestSmallLanes(t *testing.T) {
	loose := shop()
	loose.Work[0].Implementer = ""
	fuller := loose
	fuller.Work = append(slices.Clone(loose.Work), loose.Work[0])
	tests := []struct {
		name      string
		w, h      int
		data      Data
		err       error
		want, not []string
	}{
		{name: "strip", w: 100, h: 16, data: shop(),
			want: []string{" WORK ", "█ ARCHITECT-OPUS┬─  IMPL-41 ───█", "├─  IMPL-42 ┬──█ #42 ", "└──╎ #48 ", " 22M ", "▲ 39M", "IMPL-36", "0 IN QUEUE"},
			not:  []string{"●", "TOO SMALL"}},
		{name: "tree", w: 60, h: 18, data: shop(),
			want: []string{"VERIFIED 5", ":", "3 AGENTS", "├── ● IMPL-41", "40K TOKENS", "│     ╎ #48 ", "█ #37 EMAIL RECEIPTS", "+4 VERIFIED"}},
		{name: "flat", w: 40, h: 9, data: shop(),
			want: []string{"OK 5", "├ IMPL-41 █ #41 ", "      └ ╎ #48 ", "└ IMPL-37 █ #37 "},
			not:  []string{"●", "MORE", "TODO"}},
		{name: "tiny", w: 30, h: 5, data: shop(),
			want: []string{"ARCHITECT-OPUS x2", "REVIEW 1", "IMPL-39  #39", "IMPL-42  #42 #48", "▲ 39M"},
			not:  []string{"IMPL-37", "MORE", "IDLE"}},

		{name: "big from 90x24", w: 90, h: 24, data: shop(), want: []string{"3 AGENTS", "1 TO REVIEW"}},
		{name: "strip under 24 rows", w: 90, h: 23, data: shop(), want: []string{" AGENTS ", "#33 "}, not: []string{"TO REVIEW"}},
		{name: "tree under 90 cells", w: 89, h: 24, data: shop(), want: []string{"● IMPL-41"}},
		{name: "strip at 9 rows", w: 90, h: 9, data: shop(), want: []string{" AGENTS ", "#48 "}},
		{name: "tiny at 8 rows", w: 90, h: 8, data: shop(), want: []string{"IMPL-42  #42 #48"}, not: []string{" AGENTS "}},
		{name: "tiny at 39 cells", w: 39, h: 20, data: shop(), want: []string{"IMPL-42  #42 #48", "IMPL-37  #37"}},
		{name: "not tiny at 40 cells", w: 40, h: 20, data: shop(), want: []string{"● IMPL-41"}},
		{name: "tree that just fits", w: 60, h: 10, data: shop(), want: []string{"● IMPL-41"}, not: []string{"MORE", "VERIFIED 4"}},
		{name: "flat a row lower", w: 60, h: 9, data: shop(), want: []string{"├ IMPL-41 █"}, not: []string{"●", "MORE"}},

		{name: "no agent, strip", w: 100, h: 16, data: loose, want: []string{"┬──────────────█ #41 "}, not: []string{"IMPL-41"}},
		{name: "no agent, tree", w: 60, h: 18, data: loose, want: []string{"─────█ #41 ", "2 AGENTS"}},
		{name: "no agent, flat", w: 40, h: 9, data: fuller, want: []string{"─────────█ #41 "}},
		{name: "no agent, tiny", w: 30, h: 8, data: loose, want: []string{"NO AGENT #41"}},

		{name: "agents of cut tickets", w: 40, h: 9, data: crowded(5), want: []string{"8 AGENTS", " MORE"}, not: []string{"IMPL-8"}},

		{name: "many, strip", w: 100, h: 16, data: many(), want: []string{"#39 ", "#40 ", " MORE"}},
		{name: "many, tree", w: 60, h: 18, data: many(), want: []string{"#39 ", " MORE"}},
		{name: "many, flat", w: 40, h: 9, data: many(), want: []string{"#39 ", " MORE"}},
		{name: "many, tiny", w: 30, h: 5, data: many(), want: []string{"#39", "MORE"}},

		{name: "empty, strip", w: 100, h: 16, want: []string{"NOTHING NEEDS ATTENTION"}, not: []string{"MORE"}},
		{name: "empty, tree", w: 60, h: 18, want: []string{"WORK 0"}, not: []string{"MORE", "+"}},
		{name: "empty, tiny", w: 30, h: 5, want: []string{"NO ARCHITECT"}},

		{name: "error, strip", w: 100, h: 16, data: shop(), err: errors.New("locked"), want: []string{"LOAD FAILED: LOCKED"}},
		{name: "error, tree", w: 60, h: 18, data: shop(), err: errors.New("locked"), want: []string{"LOAD FAILED: LOCKED"}},
		{name: "error, flat", w: 40, h: 9, data: shop(), err: errors.New("locked"), want: []string{"LOAD FAILED: LOCKED"}},
		{name: "error, tiny", w: 30, h: 2, data: shop(), err: errors.New("locked"), want: []string{"LOAD FAILED: LOCKED"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var m tea.Model = NewLanes(nil, &config.ProjectConfig{})
			m, _ = m.Update(tea.WindowSizeMsg{Width: tt.w, Height: tt.h})
			m, _ = m.Update(loadedMsg{data: tt.data, err: tt.err})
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

// crowded is shop with n more agents for its first architect.
func crowded(n int) Data {
	d := shop()
	for i := range n {
		t := d.Work[0]
		t.ID, t.Implementer = int64(50+i), fmt.Sprint("impl-", 5+i)
		d.Work = append(d.Work, t)
	}
	return d
}

// No size from 1x1 may panic.
func TestSmallLanesSizes(t *testing.T) {
	loose := shop()
	loose.Work[0].Implementer = ""
	for name, d := range map[string]Data{"empty": {}, "shop": shop(), "many": many(), "no agent": loose} {
		loaded, _ := NewLanes(nil, &config.ProjectConfig{}).Update(loadedMsg{data: d})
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
