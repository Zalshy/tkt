package board

import (
	"cmp"
	"fmt"
	"slices"
	"strings"
	"time"

	"github.com/zalshy/tkt/internal/models"
)

const (
	agentsWidth = 18 // the agents of the big timeline
	labelRoom   = 7  // least cells between two times of the axis
)

// timeline is a screen with a time axis: from x0, span ago, to xn, now.
type timeline struct {
	screen
	x0, xn int
	span   time.Duration
}

// timeline draws the steps of the tickets in the layout that fits the window.
func (s screen) timeline() {
	t := &timeline{screen: s, span: s.span()}
	open := slices.Concat(s.waiting(), s.data.Work)
	var recent []Ticket // verified within the time on screen
	for _, v := range s.data.Verified {
		if v.InStep < t.span {
			recent = append(recent, v)
		}
	}
	all := slices.Concat(open, recent) // the last is cut first
	bottom := s.h                      // the first row the tickets may not use
	if s.err != nil {
		bottom--
	}

	tiny := s.w < tinyWidth || s.h < tinyHeight
	if !tiny && s.w >= lanesWidth {
		// The bottom line of these two shows the error.
		if s.h >= lanesHeight {
			lanes, ok := s.grow(open, recent, func(l []lane) bool { return len(l)+3*ticketCount(l) <= s.h-2 })
			if ok {
				t.full(lanes)
				return
			}
		}
		t.strip(all, len(open))
		return
	}
	if tiny {
		t.tiny(all, len(open), bottom)
	} else if lanes, ok := s.grow(open, recent, func(l []lane) bool { return 3*ticketCount(l) <= bottom-1 }); ok {
		t.corner(lanes, bottom)
	} else {
		t.flat(all, len(open), bottom)
	}
	if s.err != nil && s.h > 1 {
		s.put(1, s.h-1, clip(s.failure(), s.w-2), style{fg: amber, bold: true})
	}
}

// span is the shortest scale that holds the first step of every open ticket, or
// the longest one.
func (s screen) span() time.Duration {
	var oldest time.Duration
	for _, t := range slices.Concat(s.data.Work, s.data.Review) {
		if len(t.Steps) > 0 {
			oldest = max(oldest, s.now.Sub(t.Steps[0].Start))
		}
	}
	for _, hours := range []time.Duration{1, 2, 4, 8} {
		if oldest <= hours*time.Hour {
			return hours * time.Hour
		}
	}
	return 24 * time.Hour
}

// grow groups the open tickets and as many of the verified ones as still fit,
// and reports whether the open ones do.
func (s screen) grow(open, verified []Ticket, fits func([]lane) bool) ([]lane, bool) {
	lanes := s.group(open)
	if !fits(lanes) {
		return nil, false
	}
	for i := range verified {
		more := s.group(slices.Concat(open, verified[:i+1]))
		if !fits(more) {
			break
		}
		lanes = more
	}
	return lanes, true
}

func ticketCount(lanes []lane) (n int) {
	for _, l := range lanes {
		n += l.count()
	}
	return n
}

// pos is the column of a moment; before x0 if it is off the screen.
func (t *timeline) pos(at time.Time) int {
	return t.xn - int(float64(t.now.Sub(at))/float64(t.span)*float64(t.xn-t.x0)+.5)
}

// axis labels at most `most` intervals above the row y1, and draws a line down
// from each label to that row.
func (t *timeline) axis(most, y1 int) {
	span, cells := int(t.span.Minutes()), t.xn-t.x0
	step := span
	for _, m := range []int{10, 15, 20, 30, 60, 120, 240, 360, 480, 720} {
		if span%m == 0 && (span < 120 || m%60 == 0) && span/m <= most && m*cells >= labelRoom*span {
			step = m
			break
		}
	}
	left := t.w // where the label to the right starts
	for m := 0; m <= span; m += step {
		label, st, line := fmt.Sprintf("-%dM", m), style{fg: mid}, "┊"
		lineStyle := style{fg: dim}
		switch {
		case m == 0:
			label, st, line = "NOW", style{fg: text, bold: true}, "│"
			lineStyle.fg = green
		case span >= 120:
			label = fmt.Sprintf("-%dH", m/60)
		}
		x := t.xn - (m*cells+span/2)/span
		at := max(t.x0, min(x-width(label)/2, t.w-width(label)-1))
		if m > 0 && at+width(label) >= left {
			continue
		}
		t.put(at, 1, label, st)
		left = at
		for y := 2; y < y1; y++ {
			t.put(x, y, line, lineStyle)
		}
	}
}

// bars draws the steps of a ticket on the row y, with light on the running one.
func (t *timeline) bars(y int, tk Ticket, labels bool) {
	if len(tk.Steps) == 0 || t.xn <= t.x0 {
		return
	}
	agent := t.color(cmp.Or(tk.Implementer, tk.Architect))
	next := t.x0 // the first cell no step has taken
	if t.now.Sub(tk.Steps[0].Start) > t.span {
		t.put(next, y, "◂", style{fg: agent})
		next++
	}
	for i, step := range tk.Steps {
		live := i == len(tk.Steps)-1 && stage(tk) != 2
		a, b := max(t.pos(step.Start), next), t.pos(step.End)
		if live {
			b = t.xn
			a = min(a, b-1) // however short, it is seen
		}
		if b <= a {
			continue
		}
		next = b

		name, level, color := "WORK", .8, agent
		switch step.State {
		case models.StatusPlanning:
			name, level = "PLAN", .28
		case models.StatusDone:
			name, level = "REVIEW", .45
			if tk.Status == models.StatusDone {
				color = amber
			}
		}
		head := t.lightHead(b - a)
		for x := a; x < b; x++ {
			share := level * .8
			switch {
			case live:
				share = level * (.4 + .6*glow(head, x-a, .09))
			case stage(tk) == 2:
				share = level * .6
			}
			t.put(x, y, "▊", style{fg: mix(color, max(share, .16))})
		}
		if labels && b-a >= len(name)+3 {
			st := style{text, mix(color, .26), live}
			if live {
				st.bg = mix(color, .34)
			}
			if stage(tk) == 2 {
				st.fg = mix(text, .75)
			}
			t.put(a, y, " "+name+" ", st)
		}
	}
}

// since is how long a ticket has been where it is, marked if it waits for
// review, and its style.
func (t *timeline) since(tk Ticket) (string, style) {
	if stage(tk) == 1 {
		return "▲ " + age(tk.InStep), style{fg: amber, bold: true}
	}
	return age(tk.InStep), style{fg: t.color(cmp.Or(tk.Implementer, tk.Architect))}
}

// header is the top line of the two wide layouts.
func (t *timeline) header() {
	t.put(1, 0, "TKT // TIMELINE", style{fg: green, bold: true})
	t.right(t.w-1, 0, t.now.Format("15:04"), style{fg: mid})
	t.counts(0, 3, t.stats())
}

// full is the tree of architects and agents, each ticket's title above its bar.
func (t *timeline) full(lanes []lane) {
	t.x0, t.xn = agentsWidth+4, t.w-11
	t.header()
	t.put(1, 1, strings.Repeat("─", agentsWidth), style{fg: dim})
	t.put(2, 1, " AGENTS ", style{fg: mid})
	t.axis(6, t.h-1)

	y := 2
	for _, ln := range lanes {
		owner := t.color(ln.architect)
		fill := mix(owner, .2)
		t.put(1, y, "█"+strings.Repeat(" ", agentsWidth-1), style{owner, fill, false})
		t.put(3, y, clip(strings.ToUpper(ln.architect), agentsWidth-2), style{owner, fill, true})
		y++
		for i, a := range ln.agents {
			last := i == len(ln.agents)-1
			color := t.color(cmp.Or(a.name, ln.architect))
			for k, tk := range a.tickets {
				if !last {
					for row := y; row < y+3; row++ {
						t.put(1, row, "│", style{fg: owner})
					}
				}
				if k == 0 {
					branch := "├─"
					if last {
						branch = "└─"
					}
					if a.name == "" {
						branch += strings.Repeat("─", agentsWidth-2)
					}
					t.put(1, y, branch, style{fg: owner})
					if a.name != "" {
						t.put(4, y, clip(strings.ToUpper(a.name), agentsWidth-2), style{fg: color, bold: true})
						if used := tk.ImplementerTokens; used > 0 {
							t.put(4, y+1, tokens(used)+" TOKENS", style{fg: mix(color, .6)})
						}
					}
				}
				t.block(y, tk)
				y += 3
			}
		}
	}
	t.footer()
}

// block is a ticket of the tree: title and state above, bar and time below.
func (t *timeline) block(y int, tk Ticket) {
	color := t.color(cmp.Or(tk.Implementer, tk.Architect))
	id, title := fmt.Sprintf("#%d ", tk.ID), strings.ToUpper(tk.Title)
	idStyle, titleStyle := style{fg: color, bold: true}, style{fg: text, bold: true}
	if stage(tk) == 2 {
		idStyle.fg, titleStyle = mix(color, .7), style{fg: mix(text, .6)}
	}
	room := t.xn - 1 - t.x0
	title = clip(title, room-len(id))
	start := t.xn
	if len(tk.Steps) > 0 {
		start = t.pos(tk.Steps[0].Start)
	}
	x := max(t.x0, min(start, t.xn-1-len(id)-width(title)))
	x = t.put(x, y, id, idStyle)
	t.put(x, y, title, titleStyle)
	t.bars(y+1, tk, true)

	state := "WORK"
	switch tk.Status {
	case models.StatusPlanning:
		state = "PLANNING"
	case models.StatusDone:
		state = "REVIEW"
	case models.StatusVerified:
		state = "VERIFIED"
	}
	since, st := t.since(tk)
	stateStyle := style{fg: st.fg, bold: true}
	switch stage(tk) {
	case 0:
		st = style{fg: mid}
	case 2:
		since, st = since+" AGO", style{fg: mid}
	}
	t.put(t.xn+2, y, state, stateStyle)
	t.put(t.xn+2, y+1, since, st)
}
