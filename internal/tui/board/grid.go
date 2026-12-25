package board

import (
	"strings"

	"github.com/charmbracelet/lipgloss"
	"github.com/charmbracelet/x/ansi"
)

type style struct {
	fg, bg string // an empty bg keeps what is below
	bold   bool
}

type cell struct {
	ch string // empty for the second half of a wide character
	style
}

type grid [][]cell

func newGrid(w, h int) grid {
	g := make(grid, h)
	for y := range g {
		g[y] = make([]cell, w)
		for x := range g[y] {
			g[y][x] = cell{ch: " "}
		}
	}
	return g
}

func width(s string) int { return ansi.StringWidth(s) }

// clip cuts s to w cells, marking the cut with "…".
func clip(s string, w int) string { return ansi.Truncate(s, max(w, 0), "…") }

// put writes s from (x, y) and returns the column after it.
func (g grid) put(x, y int, s string, st style) int {
	if y < 0 || y >= len(g) {
		return x
	}
	for _, r := range s {
		w := width(string(r))
		if w == 0 {
			continue
		}
		if x < 0 || x+w > len(g[y]) {
			x += w // outside the window
			continue
		}
		c := cell{string(r), st}
		if c.bg == "" {
			c.bg = g[y][x].bg
		}
		g[y][x] = c
		if w == 2 {
			c.ch = ""
			g[y][x+1] = c
		}
		x += w
	}
	return x
}

// right writes s so that it ends before column x.
func (g grid) right(x, y int, s string, st style) { g.put(x-width(s), y, s, st) }

// box draws a frame and, if fill is set, tints its inside.
func (g grid) box(x, y, w, h int, color, fill string, dashed bool) {
	across, down := "─", "│"
	if dashed {
		across, down = "╌", "╎"
	}
	st := style{fg: color}
	g.put(x, y, "┌"+strings.Repeat(across, w-2)+"┐", st)
	g.put(x, y+h-1, "└"+strings.Repeat(across, w-2)+"┘", st)
	for j := y + 1; j < y+h-1; j++ {
		g.put(x, j, down, st)
		g.put(x+w-1, j, down, st)
		if fill != "" {
			g.put(x+1, j, strings.Repeat(" ", w-2), style{bg: fill})
		}
	}
}

// String renders the grid, styling each run of equal cells once.
func (g grid) String() string {
	lines := make([]string, len(g))
	for y, row := range g {
		var line, run strings.Builder
		for x, c := range row {
			run.WriteString(c.ch)
			if x+1 < len(row) && row[x+1].style == c.style {
				continue
			}
			s := lipgloss.NewStyle().Bold(c.bold)
			if c.fg != "" {
				s = s.Foreground(lipgloss.Color(c.fg))
			}
			if c.bg != "" {
				s = s.Background(lipgloss.Color(c.bg))
			}
			line.WriteString(s.Render(run.String()))
			run.Reset()
		}
		lines[y] = line.String()
	}
	return strings.Join(lines, "\n")
}
