package board

import (
	"fmt"
	"strings"
)

// compact is the full board without frame, spacing and log.
func (s screen) compact() {
	s.put(1, 0, "TKT // BOARD", style{fg: green, bold: true})
	s.right(s.w-1, 0, s.now.Format("15:04"), style{fg: mid})
	s.counts(0, 3, s.stats())
	s.architects(1, 1, 1, true)

	bottom := s.h - 1 // the first row the tickets may not use
	if s.h >= queueHeight {
		bottom -= 3
		s.queue(1, bottom, s.w-1, 1)
	}
	for i, c := range []struct {
		title, color string
		tickets      []Ticket
	}{
		{"WORK", green, s.data.Work},
		{"REVIEW", amber, s.waiting()},
		{"VERIFIED", green, s.data.Verified},
	} {
		x, w := s.col(i, 1, 1)
		s.put(x, 5, strings.Repeat("─", w), style{fg: mix(c.color, .55)})
		s.put(x+2, 5, " "+c.title+" ", style{fg: c.color, bold: true})
		s.right(x+w-2, 5, fmt.Sprintf(" %d ", len(c.tickets)), style{fg: c.color, bold: true})
		s.stack(x, 6, w, bottom, c.tickets, c.title == "VERIFIED")
	}

	queue := fmt.Sprintf("%d IN QUEUE", len(s.data.Queue))
	s.status(1, s.h-1, s.w-len(queue)-8)
	s.right(s.w-1, s.h-1, queue, style{fg: mid})
}

// stack fills the rows from y to bottom with boxes while they fit, then with one
// row per ticket, and counts the rest. The first ticket always has a box, and in
// VERIFIED only that one.
func (s screen) stack(x, y, w, bottom int, tickets []Ticket, verified bool) {
	const box = 7
	for i, t := range tickets {
		last := i == len(tickets)-1
		switch {
		case i == 0 || !verified && (y+box < bottom || last && y+box == bottom):
			s.card(x, y, w, t, w < narrowColumn)
			y += box
		case y < bottom-1 || last && y < bottom:
			s.item(x, y, w, 1, t)
			y++
		default:
			s.put(x+2, y, fmt.Sprintf("+%d MORE", len(tickets)-i), style{fg: mid})
			return
		}
	}
}
