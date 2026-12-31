package board

import (
	"cmp"
	"fmt"
	"slices"
	"strings"

	"github.com/zalshy/tkt/internal/models"
)

// summary is the top row of the small layouts: of the architects all, the one
// seen last, how many there are, and the clock.
func (s screen) summary(all []Architect) {
	clock, room := "", s.w-5
	if s.w >= 36 {
		clock = s.now.Format("15:04")
		room -= len(clock) + 1
	}
	if len(all) == 0 {
		s.put(3, 0, clip("NO ARCHITECT", room), style{fg: dim, bold: true})
		s.right(s.w-2, 0, clock, style{fg: mid})
		return
	}
	a := slices.MinFunc(all, func(a, b Architect) int {
		return cmp.Or(b.LastActive.Compare(a.LastActive), cmp.Compare(a.Name, b.Name))
	})
	count := ""
	if len(all) > 1 {
		count = fmt.Sprintf(" x%d", len(all))
	}
	color := s.color(a.Name)
	fill := mix(color, .2)
	s.put(1, 0, strings.Repeat(" ", max(0, s.w-2)), style{bg: fill})
	s.put(1, 0, "█", style{fg: color})
	x := s.put(3, 0, clip(strings.ToUpper(a.Name), room-len(count)), style{fg: color, bold: true})
	s.put(x, 0, count, style{fg: text, bold: true})
	s.right(s.w-2, 0, clock, style{fg: mix(color, .8)})
}

// ground draws what is behind a ticket, its tint, its bar and on one row the
// light, and returns the colours of what goes on it.
func (s screen) ground(x, y, w, rows int, status models.Status, owner, agent string) (color, fill, faded string) {
	review, verified := status == models.StatusDone, status == models.StatusVerified
	color, fill = owner, mix(owner, .16)
	if review {
		color, fill = amber, mix(amber, .16)
	}
	barColor, faded := color, color
	if verified {
		fill = mix(color, .07)
		barColor, faded = mix(color, .4), mix(color, .55)
	}
	bar := "█"
	if status == models.StatusPlanning {
		bar = "╎"
	}
	for j := range rows {
		s.put(x, y+j, strings.Repeat(" ", max(0, w)), style{bg: fill})
		s.put(x, y+j, bar, style{fg: barColor, bg: fill})
	}
	coding := s.kind == showBoard && status == models.StatusInProgress // says its news instead
	if rows == 1 && !review && !verified && !coding {                  // the light runs behind the text
		head, tint := s.lightHead(w), agent
		if status == models.StatusPlanning {
			tint = mix(agent, .6)
		}
		for i := 1; i < w; i++ {
			s.put(x+i, y, " ", style{bg: blend(tint, fill, .38*glow(head, i, .12))})
		}
	}
	return color, fill, faded
}

// item draws a ticket of the small layouts on one or two rows.
func (s screen) item(x, y, w, rows int, t Ticket) {
	review, verified := t.Status == models.StatusDone, t.Status == models.StatusVerified
	planning := t.Status == models.StatusPlanning
	owner := s.color(t.Architect)
	agent, name := owner, "NO AGENT"
	if t.Implementer != "" {
		agent, name = s.color(t.Implementer), strings.ToUpper(t.Implementer)
	}
	if s.kind == showLanes { // by agent, whose name is already beside it
		owner = agent
	}
	color, fill, faded := s.ground(x, y, w, rows, t.Status, owner, agent)
	since := age(t.InStep)
	if review {
		since = "▲ " + since
	}
	titleStyle := style{fg: text, bold: true}
	if verified {
		titleStyle = style{fg: mix(text, .55)}
	}

	id := fmt.Sprintf("#%d", t.ID)
	s.put(x+2, y, id, style{fg: faded, bold: true})
	s.right(x+w-1, y, since, style{fg: faded, bold: review})
	room := w - len(id) - width(since) - 5
	if rows == 1 && w >= 48 && t.Implementer != "" && s.kind != showLanes {
		chip := " " + clip(name, w/3) + " "
		fg, bg := agent, mix(agent, .26)
		if verified {
			fg, bg = mix(agent, .6), mix(agent, .12)
		}
		s.right(x+w-2-width(since), y, chip, style{fg, bg, true})
		room -= width(chip) + 1
	}
	coding := s.kind == showBoard && t.Status == models.StatusInProgress
	if rows == 1 && coding {
		line, tail, _ := news(t)
		if n := min(width(line+" "+tail), room/2); n > 0 {
			s.news(x+3+len(id)+room-n, y, n, t, fill) // where the title ends
			room -= n + 1
		}
	}
	s.put(x+3+len(id), y, clip(strings.ToUpper(t.Title), room), titleStyle)
	if rows == 1 {
		return
	}

	named := w - 6
	if coding {
		named = w / 3 // leaves room for the news
	}
	end := s.put(x+2, y+1, " "+clip(name, named)+" ", style{agent, mix(agent, .26), true}) + 1
	n := x + w - 1 - end
	switch {
	case review:
		s.put(end, y+1, clip(strings.ToUpper(t.Architect)+" TO VERIFY", n), style{fg: amber})
	case verified:
		s.put(end, y+1, clip("VERIFIED", n), style{fg: mix(color, .6)})
	case planning:
		s.light(end, y+1, n, mix(agent, .55), fill)
	case coding:
		s.news(end, y+1, n, t, fill)
	default:
		s.light(end, y+1, n, agent, fill)
	}
}

// shortStats are the stats and their gap, shortened for a narrow window.
func (s screen) shortStats() ([]stat, int) {
	stats := s.stats()
	if s.w >= 48 {
		return stats, 3
	}
	stats = stats[1:]
	stats[2].label = "OK"
	return stats, 2
}

// columns is the layout of a wide and short window.
func (s screen) columns() {
	s.summary(s.data.Architects)
	w := (s.w - 6) / 3
	last := s.h - 3 // a row stays empty above the prompt
	for i, c := range []struct {
		title, color string
		tickets      []Ticket
	}{
		{"WORK", green, s.data.Work},
		{"REVIEW", amber, s.waiting()},
		{"VERIFIED", green, s.data.Verified},
	} {
		x := 1 + i*(w+2)
		s.put(x, 2, c.title, style{fg: c.color, bold: true})
		s.right(x+w, 2, fmt.Sprint(len(c.tickets)), style{fg: c.color, bold: true})
		s.put(x, 3, strings.Repeat("─", w), style{fg: mix(c.color, .55)})
		y := 4
		for j, t := range c.tickets {
			rows := 2
			if t.Status == models.StatusVerified && j > 0 {
				rows = 1
			}
			// Unless it is the last one, keep room for "+N MORE" below.
			if y+rows-1 > last || j < len(c.tickets)-1 && y+rows+1 > last {
				s.put(x+2, y, fmt.Sprintf("+%d MORE", len(c.tickets)-j), style{fg: mid})
				break
			}
			s.item(x, y, w, rows, t)
			y += rows + 1
		}
	}
	queue := fmt.Sprintf("%d IN QUEUE", len(s.data.Queue))
	s.status(1, s.h-1, s.w-len(queue)-8)
	s.right(s.w-1, s.h-1, queue, style{fg: mid})
}

// list is the layout of a narrow or very short window.
func (s screen) list() {
	s.summary(s.data.Architects)
	bottom := s.h // the first row the list may not use
	if s.err != nil {
		bottom--
	}
	stats, gap := s.shortStats()
	if bottom > 1 {
		s.counts(1, gap, stats)
	}
	y := 2
	if s.h > 8 {
		s.put(1, 2, strings.Repeat("─", max(0, s.w-2)), style{fg: dim})
		y = 3
	}

	open := slices.Concat(s.waiting(), s.data.Work)
	rows, space, room := 1, 0, max(0, bottom-y)
	switch {
	case len(open)*3-1 <= room:
		rows, space = 2, 1
	case len(open)*2 <= room:
		rows = 2
	}
	shown := len(open)
	if shown*rows > room {
		shown = max(0, room-1)
	}
	for _, t := range open[:shown] {
		s.item(1, y, s.w-2, rows, t)
		y += rows + space
	}
	switch {
	case shown < len(open):
		if room > 0 {
			s.put(3, y, fmt.Sprintf("+%d MORE", len(open)-shown), style{fg: mid})
		}
	default:
		for _, t := range s.data.Verified {
			if y >= bottom {
				break
			}
			s.item(1, y, s.w-2, 1, t)
			y += 1 + space
		}
	}
	if s.err != nil && s.h > 1 {
		s.put(1, s.h-1, clip(s.failure(), s.w-2), style{fg: amber, bold: true})
	}
}
