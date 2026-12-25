package board

import (
	"cmp"
	"fmt"
	"slices"
	"strings"

	"github.com/zalshy/tkt/internal/models"
)

const (
	tinyWidth, tinyHeight = 40, 9 // below either, Lanes lists only the agents
	clockWidth            = 56    // from which the tree shows the time
)

// smallLanes draws Lanes in a window too small for its boxes.
func (s screen) smallLanes() {
	open := slices.Concat(s.waiting(), s.data.Work)
	all := slices.Concat(open, s.data.Verified[:min(len(s.data.Verified), 1)]) // the last is cut first
	bottom := s.h                                                              // the first row the lanes may not use
	s.agents = s.agentCounts(all)
	if s.err != nil {
		bottom--
	}
	switch {
	case s.w < tinyWidth || s.h < tinyHeight:
		s.tiny(all, bottom)
	case s.w >= lanesWidth:
		s.strip(all, len(open))
		return // its bottom line shows the error
	case laneRows(s.group(open), 1, 1, 1) <= bottom-2:
		s.tree(all, len(open), bottom)
	default:
		s.flat(all, len(open), bottom)
	}
	if s.err != nil && s.h > 1 {
		s.put(1, s.h-1, clip(s.failure(), s.w-2), style{fg: amber, bold: true})
	}
}

// laneRows is how many rows lanes take: bar for each architect, name for each
// agent, one for each ticket and gap between architects.
func laneRows(lanes []lane, bar, name, gap int) int {
	rows := gap * max(0, len(lanes)-1)
	for _, l := range lanes {
		rows += bar + l.count()
		for _, a := range l.agents {
			if a.name != "" {
				rows += name
			}
		}
	}
	return rows
}

// fit groups as many of the tickets as take no more than rows, keeping a row to
// count the open ones it leaves out.
func (s screen) fit(all []Ticket, open, rows, bar, name, gap int) (lanes []lane, hidden int) {
	n := len(all)
	lanes = s.group(all)
	for n > 0 && (laneRows(lanes, bar, name, gap) > rows || n < open && laneRows(lanes, bar, name, gap) > rows-1) {
		n--
		lanes = s.group(all[:n])
	}
	return lanes, max(0, open-n)
}

// column is the width of the longest name, within least and most.
func column(names []string, least, most int) int {
	for _, n := range names {
		least = max(least, min(width(n), most))
	}
	return least
}

func agentNames(lanes []lane) (names []string) {
	for _, l := range lanes {
		for _, a := range l.agents {
			names = append(names, a.name)
		}
	}
	return names
}

// strip is a wide and short window: one row per ticket, still moving from Work
// to Verified.
func (s screen) strip(all []Ticket, open int) {
	lanes, hidden := s.fit(all, open, s.h-3, 0, 0, 1)
	architects := make([]string, len(lanes))
	for i, ln := range lanes {
		architects[i] = ln.architect
	}
	aw := column(architects, 14, 22) + 2
	l := &lanesScreen{screen: s, ix: aw + 4, iw: column(agentNames(lanes), 7, 16) + 2}
	l.rx = l.ix + l.iw + 3
	l.rw = s.w - 1 - l.rx
	l.bw = l.rw * 3 / 5
	l.put(1, 1, strings.Repeat("─", s.w-2), style{fg: dim})
	l.header(aw, 0)

	y := 2
	for _, ln := range lanes {
		owner := s.color(ln.architect)
		fill := mix(owner, .2)
		s.put(1, y, "█"+strings.Repeat(" ", aw-1), style{owner, fill, false})
		s.put(3, y, clip(strings.ToUpper(ln.architect), aw-2), style{owner, fill, true})
		for i, a := range ln.agents {
			last := i == len(ln.agents)-1
			color := s.color(cmp.Or(a.name, ln.architect))
			for k, t := range a.tickets {
				branch := "│"
				switch {
				case k > 0 && last:
					branch = " "
				case k > 0:
				case i == 0 && last:
					branch = "─"
				case i == 0:
					branch = "┬"
				case last:
					branch = "└"
				default:
					branch = "├"
				}
				s.put(aw+1, y, branch, style{fg: owner})
				end := l.ix + l.iw // where the wire to the ticket starts
				switch {
				case a.name == "":
					s.put(aw+2, y, strings.Repeat("─", l.rx-aw-2), style{fg: color})
				case k == 0:
					fill := mix(color, .26)
					s.put(aw+2, y, "─", style{fg: color})
					s.put(l.ix, y, strings.Repeat(" ", l.iw), style{bg: fill})
					s.put(l.ix+1, y, clip(strings.ToUpper(a.name), l.iw-1), style{color, fill, true})
					wire := "───"
					if len(a.tickets) > 1 {
						wire = "┬──"
					}
					s.put(end, y, wire, style{fg: color})
				case k < len(a.tickets)-1:
					s.put(end, y, "├──", style{fg: color})
				default:
					s.put(end, y, "└──", style{fg: color})
				}
				l.trail(y, t, color)
				s.item(l.place(stage(t)), y, l.bw, 1, t)
				y++
			}
		}
		y++
	}

	switch {
	case hidden > 0:
		s.put(l.rx+2, s.h-2, fmt.Sprintf("+%d MORE", hidden), style{fg: mid})
	case len(s.data.Verified) > 1 && s.h-2-y > 0:
		l.older(y, s.data.Verified[1:], 0)
	}
	s.footer()
}

// bar is the row of an architect in the trees.
func (s screen) bar(y int, ln lane) {
	color := s.color(ln.architect)
	fill := mix(color, .2)
	count := s.agents[ln.architect]
	s.put(1, y, "█"+strings.Repeat(" ", s.w-3), style{color, fill, false})
	s.put(3, y, clip(strings.ToUpper(ln.architect), s.w-6-len(count)), style{color, fill, true})
	s.right(s.w-2, y, count, style{fg: mix(color, .8), bg: fill})
}

// tree has each architect, its agents and their tickets on rows of their own.
func (s screen) tree(all []Ticket, open, bottom int) {
	stats, gap := s.shortStats()
	s.counts(0, gap, stats)
	if s.w >= clockWidth {
		s.right(s.w-2, 0, s.now.Format("15:04"), style{fg: mid})
	}
	s.put(1, 1, strings.Repeat("─", s.w-2), style{fg: dim})

	lanes, hidden := s.fit(all, open, bottom-2, 1, 1, 1)
	verified := len(s.data.Verified)
	y := 2
	for _, ln := range lanes {
		owner := s.color(ln.architect)
		s.bar(y, ln)
		y++
		for i, a := range ln.agents {
			last := i == len(ln.agents)-1
			branch := "├──"
			if last {
				branch = "└──"
			}
			color := s.color(cmp.Or(a.name, ln.architect))
			if a.name != "" {
				s.put(2, y, branch, style{fg: owner})
				s.put(6, y, "●", style{fg: color})
				label := ""
				if used := a.tickets[0].ImplementerTokens; used > 0 {
					label = tokens(used) + " TOKENS"
				}
				s.put(8, y, clip(strings.ToUpper(a.name), s.w-11-len(label)), style{fg: color, bold: true})
				s.right(s.w-2, y, label, style{fg: mix(color, .6)})
				y++
			}
			for _, t := range a.tickets {
				switch {
				case a.name == "":
					s.put(2, y, branch+"───", style{fg: owner})
				case !last:
					s.put(2, y, "│", style{fg: owner})
				}
				if stage(t) == 2 {
					verified--
				}
				s.item(8, y, s.w-9, 1, t)
				y++
			}
		}
		y++
	}

	if len(lanes) > 0 {
		y-- // the row after the last lane
	}
	switch {
	case hidden > 0:
		s.put(8, y, fmt.Sprintf("+%d MORE", hidden), style{fg: mid})
	case verified > 0 && y < bottom:
		if len(lanes) > 0 && y+1 < bottom {
			y++ // apart from the lanes, if that leaves it a row
		}
		s.put(8, y, fmt.Sprintf("+%d VERIFIED", verified), style{fg: mid})
	}
}

// flat is the tree with an agent and its ticket on one row.
func (s screen) flat(all []Ticket, open, bottom int) {
	stats, gap := s.shortStats()
	s.counts(0, gap, stats)

	lanes, hidden := s.fit(all, open, bottom-1, 1, 0, 0)
	nw := column(agentNames(lanes), 7, s.w/4)
	x := nw + 4 // the tickets
	y := 1
	for _, ln := range lanes {
		owner := s.color(ln.architect)
		s.bar(y, ln)
		y++
		for i, a := range ln.agents {
			last := i == len(ln.agents)-1
			color := s.color(cmp.Or(a.name, ln.architect))
			for k, t := range a.tickets {
				branch := "│"
				switch {
				case k == 0 && last:
					branch = "└"
				case k == 0:
					branch = "├"
				case last:
					branch = " "
				}
				s.put(1, y, branch, style{fg: owner})
				switch {
				case a.name == "":
					s.put(2, y, strings.Repeat("─", x-2), style{fg: owner})
				case k == 0:
					s.put(3, y, clip(strings.ToUpper(a.name), nw), style{fg: color, bold: true})
				default:
					s.put(x-2, y, "└", style{fg: color})
				}
				s.item(x, y, s.w-1-x, 1, t)
				y++
			}
		}
	}
	if hidden > 0 {
		s.put(3, y, fmt.Sprintf("+%d MORE", hidden), style{fg: mid})
	}
}

// tiny lists the agents, those with a review first.
func (s screen) tiny(all []Ticket, bottom int) {
	lanes := s.group(all)
	var agents []agent
	for _, ln := range lanes {
		for _, ag := range ln.agents {
			// Reviews first, the longest waiting leading, and verified last.
			slices.SortStableFunc(ag.tickets, func(a, b Ticket) int {
				if stage(a) == 1 && stage(b) == 1 {
					return cmp.Compare(b.InStep, a.InStep)
				}
				return cmp.Compare(urgency(a), urgency(b))
			})
			if ag.name == "" {
				ag.name = "NO AGENT"
			}
			agents = append(agents, ag)
		}
	}
	slices.SortStableFunc(agents, func(a, b agent) int {
		return cmp.Compare(urgency(a.tickets[0]), urgency(b.tickets[0]))
	})

	s.summary(s.architectsOf(lanes))
	if bottom > 1 {
		stats, gap := s.shortStats()
		s.counts(1, gap, stats)
	}
	open := 0
	for _, a := range agents {
		if stage(a.tickets[0]) < 2 {
			open++
		}
	}
	room := max(0, bottom-2)
	shown := min(len(agents), room)
	if open > room {
		shown = max(0, room-1)
	}
	names := make([]string, len(agents))
	for i, a := range agents {
		names[i] = a.name
	}
	nw := column(names, 8, s.w/3)
	for i, a := range agents[:shown] {
		s.tinyLine(2+i, nw, a)
	}
	if open > shown && room > 0 {
		s.put(3, 2+shown, fmt.Sprintf("+%d MORE", open-shown), style{fg: mid})
	}
}

// architectsOf returns the architect of each lane, only named if its session
// has ended.
func (s screen) architectsOf(lanes []lane) (architects []Architect) {
	for _, ln := range lanes {
		a := Architect{Name: ln.architect}
		if i := slices.IndexFunc(s.data.Architects, func(o Architect) bool { return o.Name == a.Name }); i >= 0 {
			a = s.data.Architects[i]
		}
		architects = append(architects, a)
	}
	return architects
}

// urgency puts review before work, and work before verified.
func urgency(t Ticket) int { return [3]int{1, 0, 2}[stage(t)] }

// tinyLine draws an agent, the numbers of its tickets and the age of the first.
func (s screen) tinyLine(y, nw int, a agent) {
	t := a.tickets[0]
	owner := s.color(cmp.Or(t.Implementer, t.Architect))
	_, fill, faded := s.ground(1, y, s.w-2, 1, t.Status, owner, owner)
	since := age(t.InStep)
	review := t.Status == models.StatusDone
	if review {
		since = "▲ " + since
	}
	name, ids := owner, text
	if t.Status == models.StatusVerified {
		name, ids = faded, mix(text, .55)
	}
	var numbers []string
	for _, t := range a.tickets {
		numbers = append(numbers, fmt.Sprintf("#%d", t.ID))
	}
	end := s.w - 2 // where the name and the numbers must stop
	if end-width(since) > 4 {
		s.right(end, y, since, style{fg: faded, bg: fill, bold: review})
		end -= width(since) + 1
	}
	s.put(3, y, clip(strings.ToUpper(a.name), min(nw, end-3)), style{name, fill, true})
	s.put(4+nw, y, clip(strings.Join(numbers, " "), end-4-nw), style{ids, fill, true})
}
