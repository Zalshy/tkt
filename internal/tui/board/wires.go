package board

import (
	"math"
	"slices"
)

// wires collects Braille dots, 2 x 4 to a cell, and the dots that travel on them.
type wires struct {
	cells map[point]wireCell
	marks []point // the cells of the travelling dots
}

type point struct{ x, y int }

type wireCell struct {
	bits  rune
	color string // of the first wire through the cell
}

// curve maps 0 to 1 onto a place counted in dots.
type curve func(t float64) (x, y float64)

// bezier leaves a flat and arrives at b flat.
func bezier(ax, ay, bx, by float64) curve {
	m := (bx - ax) / 2
	return func(t float64) (float64, float64) {
		u := 1 - t
		a, b, c, d := u*u*u, 3*u*u*t, 3*u*t*t, t*t*t
		return a*ax + b*(ax+m) + c*(bx-m) + d*bx, (a+b)*ay + (c+d)*by
	}
}

// add draws f; with dashed it has gaps that move by offset.
func (w *wires) add(f curve, color string, dashed bool, offset float64) {
	const steps, dash = 200, 4.0
	length := 0.0
	px, py := f(0)
	for i := range steps + 1 {
		x, y := f(float64(i) / steps)
		length += math.Hypot(x-px, y-py)
		px, py = x, y
		if dashed && math.Mod(length+offset, 2*dash) >= dash {
			continue
		}
		dx, dy := int(math.Round(x)), int(math.Round(y))
		at := point{dx / 2, dy / 4}
		c, ok := w.cells[at]
		if !ok {
			c.color = color
		}
		// Braille numbers the two columns top down, but the bottom row last.
		c.bits |= [2][4]rune{{0x01, 0x02, 0x04, 0x40}, {0x08, 0x10, 0x20, 0x80}}[dx%2][dy%4]
		w.cells[at] = c
	}
}

// mark puts a travelling dot at t along f.
func (w *wires) mark(f curve, t float64) {
	x, y := f(t)
	w.marks = append(w.marks, point{int(x / 2), int(y / 4)})
}

// draw puts the wires into the empty cells of g.
func (w *wires) draw(g grid) {
	free := func(p point, over ...string) bool {
		return p.y >= 0 && p.y < len(g) && p.x >= 0 && p.x < len(g[p.y]) && g[p.y][p.x].bg == "" && slices.Contains(over, g[p.y][p.x].ch)
	}
	for p, c := range w.cells {
		if free(p, " ") {
			g.put(p.x, p.y, string(0x2800+c.bits), style{fg: c.color})
		}
	}
	for _, p := range w.marks {
		var under string
		if c, ok := w.cells[p]; ok {
			under = string(0x2800 + c.bits)
		}
		if free(p, " ", "─", "·", under) {
			g.put(p.x, p.y, "●", style{fg: text})
		}
	}
}
