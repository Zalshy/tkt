package board

import (
	"cmp"
	"fmt"
	"math"
	"slices"
	"strings"
	"time"

	"github.com/zalshy/tkt/internal/models"
)

const (
	lanesWidth, lanesHeight = 90, 24
	wideLanes               = 110 // from which the agent column is wide
	architectWidth          = 18
	boxRows                 = 4
)

// lane is an architect with its tickets, by agent.
type lane struct {
	architect string
	agents    []agent
}

// agent is an implementer with its tickets; a ticket without one has its own.
type agent struct {
	name    string
	tickets []Ticket
}

// lanesScreen is a screen with the columns of Lanes.
type lanesScreen struct {
	screen
	ix, iw int // the agents
	rx, rw int // the tickets
	bw     int // one ticket
	lines  bool
	wires  wires
}

// stage is 0 for work, 1 for review and 2 for verified.
func stage(t Ticket) int {
	switch t.Status {
	case models.StatusDone:
		return 1
	case models.StatusVerified:
		return 2
	}
	return 0
}

// group sorts tickets into lanes: architects as old as they are, agents and
// their tickets from left to right.
func (s screen) group(tickets []Ticket) []lane {
	tickets = slices.Clone(tickets)
	slices.SortFunc(tickets, func(a, b Ticket) int {
		return cmp.Or(cmp.Compare(stage(a), stage(b)), cmp.Compare(a.ID, b.ID))
	})
	var lanes []lane
	for _, t := range tickets {
		i := slices.IndexFunc(lanes, func(l lane) bool { return l.architect == t.Architect })
		if i < 0 {
			i, lanes = len(lanes), append(lanes, lane{architect: t.Architect})
		}
		l := &lanes[i]
		j := slices.IndexFunc(l.agents, func(a agent) bool { return a.name != "" && a.name == t.Implementer })
		if j < 0 {
			j, l.agents = len(l.agents), append(l.agents, agent{name: t.Implementer})
		}
		l.agents[j].tickets = append(l.agents[j].tickets, t)
	}
	rank := func(name string) int {
		i := slices.IndexFunc(s.data.Architects, func(a Architect) bool { return a.Name == name })
		if i < 0 {
			return len(s.data.Architects) // its session has ended
		}
		return i
	}
	slices.SortFunc(lanes, func(a, b lane) int {
		return cmp.Or(cmp.Compare(rank(a.architect), rank(b.architect)), cmp.Compare(a.architect, b.architect))
	})
	return lanes
}

func (l lane) count() (n int) {
	for _, a := range l.agents {
		n += len(a.tickets)
	}
	return n
}

// linesHeight is how many rows the lanes take with a line for each ticket.
func linesHeight(lanes []lane) int {
	rows := max(0, len(lanes)-1)
	for _, l := range lanes {
		rows += max(l.count(), boxRows) // the architect keeps its box
	}
	return rows
}

// lanesView draws who works on what, from left to right.
func (s screen) lanesView() {
	if s.w < lanesWidth || s.h < lanesHeight {
		s.smallLanes()
		return
	}
	l := &lanesScreen{screen: s, iw: 13, wires: wires{cells: map[point]wireCell{}}}
	if s.w >= wideLanes {
		l.iw = 18
	}
	l.ix = 1 + architectWidth + 5
	l.rx = l.ix + l.iw + 5
	l.rw = s.w - 1 - l.rx
	l.bw = max(30, min(l.rw-14, int(math.Round(float64(l.rw)*.56))))
	l.header(architectWidth, 1)
	l.tickets()
	l.wires.draw(l.grid)
	l.footer()
}

// footer is the bottom line: what needs attention and the queue.
func (s screen) footer() {
	queue := fmt.Sprintf("%d IN QUEUE", len(s.data.Queue))
	s.status(1, s.h-1, s.w-len(queue)-8)
	s.right(s.w-1, s.h-1, queue, style{fg: mid})
}

// header draws the counts and the column titles over architects aw wide, the
// agents' title gap cells into its column.
func (l *lanesScreen) header(aw, gap int) {
	l.put(1, 0, "TKT // LANES", style{fg: green, bold: true})
	l.right(l.w-1, 0, l.now.Format("15:04"), style{fg: mid})
	l.counts(0, 3, l.stats())
	rule := func(x, w int) { l.put(x, 1, strings.Repeat("─", w), style{fg: dim}) }
	rule(1, aw)
	rule(l.ix, l.iw)
	rule(l.rx, l.rw)
	l.put(2, 1, " ARCHITECTS ", style{fg: mid})
	l.put(l.ix+gap, 1, " AGENTS ", style{fg: mid})
	l.put(l.rx+1, 1, " WORK ", style{fg: green, bold: true})
	l.put(l.rx+(l.rw-8)/2, 1, " REVIEW ", style{fg: amber, bold: true})
	l.right(l.rx+l.rw-1, 1, " VERIFIED ", style{fg: green, bold: true})
}

// place is where ticket column q starts.
func (l *lanesScreen) place(q int) int { return l.rx + q*(l.rw-l.bw)/2 }

// recent is the tickets verified less than an hour ago, newest first, at most 3.
func (s screen) recent() []Ticket {
	n := 0
	for n < min(len(s.data.Verified), 3) && s.data.Verified[n].InStep < time.Hour {
		n++
	}
	return s.data.Verified[:n]
}

// tickets draws the lanes of the open tickets, and below them the recent ones
// and the start of the queue.
func (l *lanesScreen) tickets() {
	all := slices.Concat(l.waiting(), l.data.Work) // the last is cut first
	rows := l.h - 3                                // between the headings and the bottom line
	l.agents = l.agentCounts(all)
	lanes := l.group(all)
	hidden := 0
	if l.lines = boxRows*len(all) > rows; l.lines {
		for linesHeight(lanes) > rows-min(hidden, 1) { // a row for "+N MORE"
			hidden++
			lanes = l.group(all[:len(all)-hidden])
		}
	}

	y := 2
	for _, ln := range lanes {
		n := ln.count()
		height, top := boxRows*n, y
		if l.lines {
			height = max(n, boxRows)
			top = y + (height-n)/2
		}
		step, mid := boxRows, 1 // from the top of a ticket to the row of its title
		if l.lines {
			step, mid = 1, 0
		}
		architectY := (2*top + step*(n-1)) / 2
		if l.lines {
			architectY = y + (height-boxRows)/2
		}
		l.architect(architectY, ln)
		from := func(x, y int) (float64, float64) { return float64(2 * x), float64(4*y + 2) }
		ax, ay := from(1+architectWidth, architectY+1)
		ax++

		for _, a := range ln.agents {
			agentY := top + step*(len(a.tickets)-1)/2
			top += step * len(a.tickets)
			first := top - step*len(a.tickets)
			color := l.color(cmp.Or(a.name, ln.architect))
			var toX, toY float64
			if a.name != "" {
				l.agent(agentY, a, color)
				toX, toY = from(l.ix-1, agentY+mid)
				wire := bezier(ax, ay, toX, toY)
				if allIn(a.tickets, 1) {
					phase := float64(l.frame%48) / 48
					l.wires.add(wire, amber, true, 16*phase)
				} else {
					l.wires.add(wire, color, false, 0)
				}
			}
			for k, t := range a.tickets {
				ty := first + step*k
				endX, endY := from(l.rx-1, ty+mid)
				var wire curve
				if a.name != "" {
					startX, startY := from(l.ix+l.iw, agentY+mid)
					wire = bezier(startX+1, startY, endX, endY)
				} else {
					// Straight through the agents column, where its row is empty.
					joinX, joinY := from(l.ix-1, ty+mid)
					bend := bezier(ax, ay, joinX, joinY)
					l.wires.add(bend, color, false, 0)
					wire = bezier(joinX, joinY, endX, endY)
				}
				l.wires.add(wire, color, false, 0)
				l.ticket(ty, t, color)
			}
		}
		y += height
		if l.lines {
			y++
		}
	}

	if hidden > 0 {
		l.put(l.rx+2, l.h-2, fmt.Sprintf("+%d MORE", hidden), style{fg: mid})
		return
	}
	recent := l.recent()
	recent = recent[:max(0, min(len(recent), l.h-2-y))]
	l.older(y, recent)
	l.next(y + len(recent))
}

// next draws a line for each of the first 3 queued tickets there is room for,
// from the row y.
func (l *lanesScreen) next(y int) {
	for i, t := range l.data.Queue[:max(0, min(len(l.data.Queue), 3, l.h-2-y))] {
		if i == 0 {
			l.put(l.ix+1, y, "NEXT", style{fg: mid, bold: true})
		}
		at := l.put(l.rx, y+i, fmt.Sprintf("#%d", t.ID), style{fg: green}) + 1
		end := l.rx + l.rw
		if len(t.BlockedBy) > 0 {
			ids := make([]string, len(t.BlockedBy))
			for k, id := range t.BlockedBy {
				ids[k] = fmt.Sprintf("#%d", id)
			}
			mark := clip("BLOCKED BY "+strings.Join(ids, ", "), end-at)
			l.right(end, y+i, mark, style{fg: amber})
			end -= width(mark) + 1
		}
		l.put(at, y+i, clip(strings.ToUpper(t.Title), end-at), style{fg: mid})
	}
}

func allIn(tickets []Ticket, q int) bool {
	return !slices.ContainsFunc(tickets, func(t Ticket) bool { return stage(t) != q })
}

// agentCounts says how many agents with an open ticket each architect of the
// tickets has.
func (s screen) agentCounts(tickets []Ticket) map[string]string {
	counts := map[string]string{}
	for _, l := range s.group(tickets) {
		n := 0
		for _, a := range l.agents {
			if a.name != "" && slices.ContainsFunc(a.tickets, func(t Ticket) bool { return stage(t) < 2 }) {
				n++
			}
		}
		counts[l.architect] = fmt.Sprintf("%d AGENTS", n)
		if n == 1 {
			counts[l.architect] = "1 AGENT"
		}
	}
	return counts
}

func (l *lanesScreen) architect(y int, ln lane) {
	color := l.color(ln.architect)
	fill := mix(color, .2)
	review := 0
	for _, t := range l.data.Review {
		if t.Architect == ln.architect {
			review++
		}
	}
	first := l.agents[ln.architect]
	second := style{mix(color, .8), fill, false}
	if review > 0 {
		second = style{amber, fill, true}
	}
	l.box(1, y, architectWidth, boxRows, color, fill, false)
	l.put(2, y, " "+clip(strings.ToUpper(ln.architect), architectWidth-4)+" ", style{fg: color, bold: true})
	l.put(3, y+1, clip(first, architectWidth-4), style{text, fill, true})
	l.put(3, y+2, clip(fmt.Sprintf("%d TO REVIEW", review), architectWidth-4), second)
}

func (l *lanesScreen) agent(y int, a agent, color string) {
	fill := mix(color, .2)
	name, used := strings.ToUpper(a.name), a.tickets[0].ImplementerTokens
	if l.lines {
		label := ""
		if used > 0 && width(name)+len(tokens(used)) <= l.iw-2 {
			label = tokens(used)
		}
		l.put(l.ix, y, "█"+strings.Repeat(" ", l.iw-1), style{color, fill, false})
		l.put(l.ix+1, y, clip(name, l.iw-1), style{color, fill, true})
		l.right(l.ix+l.iw, y, label, style{fg: mix(color, .75), bg: fill})
		return
	}
	state := style{text, fill, true}
	line := [3]string{"WORKING", "IN REVIEW", "FINISHED"}[stage(a.tickets[0])]
	if len(a.tickets) > 1 {
		line = fmt.Sprintf("%d TICKETS", len(a.tickets))
	}
	if allIn(a.tickets, 1) {
		state.fg = amber
	}
	l.box(l.ix, y, l.iw, boxRows, color, fill, false)
	l.put(l.ix+1, y, " "+clip(name, l.iw-4)+" ", style{fg: color, bold: true})
	l.put(l.ix+2, y+1, clip(line, l.iw-4), state)
	if used > 0 {
		label := tokens(used)
		if l.iw >= 15 {
			label += " TOKENS"
		}
		l.put(l.ix+2, y+2, clip(label, l.iw-4), style{fg: mix(color, .75), bg: fill})
	}
}

// ticket draws a ticket in its column, the time its work took behind it and
// dots ahead of it.
func (l *lanesScreen) ticket(y int, t Ticket, color string) {
	q := stage(t)
	x := l.place(q)
	row := y
	if !l.lines {
		row++
	}
	l.trail(row, t, color)

	fill, border := mix(color, .16), color
	if q == 1 {
		border = amber
	}
	id, since, title := fmt.Sprintf("#%d", t.ID), age(t.InStep), strings.ToUpper(t.Title)
	if l.lines {
		bar := "█"
		if t.Status == models.StatusPlanning {
			bar = "╎"
		}
		if q == 1 {
			since = "▲ " + since
		}
		l.put(x, y, bar+strings.Repeat(" ", l.bw-1), style{border, fill, false})
		at := l.put(x+2, y, id, style{color, fill, true}) + 1
		l.put(at, y, clip(title, x+l.bw-2-width(since)-at), style{text, fill, true})
		l.right(x+l.bw-1, y, since, style{fg: border, bg: fill})
		return
	}

	l.box(x, y, l.bw, boxRows, border, fill, t.Status == models.StatusPlanning)
	l.put(x+2, y, " "+id+" ", style{fg: color, bold: true})
	l.right(x+l.bw-2, y, " "+since+" ", style{fg: border})
	room := l.bw - 4
	l.put(x+2, y+1, clip(title, room), style{text, fill, true})
	switch t.Status {
	case models.StatusDone:
		line := "▲ TO VERIFY"
		if l.bw >= 30 {
			line = "▲ " + clip(strings.ToUpper(t.Architect), room-width("▲  TO VERIFY")) + " TO VERIFY"
		}
		l.put(x+2, y+2, clip(line, room), style{amber, fill, true})
	case models.StatusVerified:
		l.put(x+2, y+2, clip("VERIFIED   REVIEW "+age(t.InReview), room), style{fg: mix(color, .8), bg: fill})
	default:
		state, light := "CODING", color
		if t.Status == models.StatusPlanning {
			state, light = "PLANNING", mix(color, .55)
		}
		at := l.put(x+2, y+2, state, style{fg: color, bg: fill}) + 1
		if t.Status == models.StatusInProgress {
			l.news(at, y+2, x+l.bw-2-at, t, fill)
			return
		}
		l.light(at, y+2, x+l.bw-2-at, light, fill)
	}
}

// trail draws the line behind a ticket, with the time its work took, and the
// dots ahead of it.
func (l *lanesScreen) trail(row int, t Ticket, color string) {
	x := l.place(stage(t))
	if stage(t) > 0 {
		l.put(l.rx, row, strings.Repeat("─", x-l.rx), style{fg: color})
		if label := " " + age(t.InWork) + " "; x-l.rx >= len(label)+2 {
			l.put(l.rx+(x-l.rx-len(label))/2, row, label, style{fg: mix(color, .9)})
		}
	}
	l.put(x+l.bw, row, strings.Repeat("·", l.rx+l.rw-x-l.bw), style{fg: dim})
}

// older draws a dimmed line for each verified ticket from the row y.
func (l *lanesScreen) older(y int, tickets []Ticket) {
	x := l.place(2)
	for i, t := range tickets {
		row := y + i
		color := l.color(cmp.Or(t.Implementer, t.Architect))
		faded, fill := mix(color, .5), mix(color, .07)
		l.put(l.ix+2, row, clip(strings.ToUpper(t.Implementer), l.iw-2), style{fg: faded})
		l.put(l.ix+l.iw+1, row, strings.Repeat("─", x-l.ix-l.iw-2), style{fg: mix(color, .3)})
		l.put(x, row, "█"+strings.Repeat(" ", l.bw-1), style{mix(color, .4), fill, false})
		since := age(t.InStep)
		at := l.put(x+2, row, fmt.Sprintf("#%d", t.ID), style{faded, fill, true}) + 1
		l.put(at, row, clip(strings.ToUpper(t.Title), x+l.bw-2-len(since)-at), style{fg: mix(text, .55), bg: fill})
		l.right(x+l.bw-1, row, since, style{fg: faded, bg: fill})
	}
}
