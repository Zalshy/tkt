package board

import (
	"cmp"
	"fmt"
	"strings"

	"github.com/zalshy/tkt/internal/models"
)

// strip is a wide window: one line per ticket.
func (t *timeline) strip(all []Ticket, open int) {
	lanes, hidden := t.fit(all, open, t.h-3, 0, 0, 0)
	nw := column(agentNames(lanes), 7, 14)
	t.x0, t.xn = nw+36, t.w-11
	t.header()
	t.put(1, 1, strings.Repeat("─", t.x0-4), style{fg: dim})
	t.put(2, 1, " AGENTS ", style{fg: mid})
	t.put(nw+5, 1, " TICKETS ", style{fg: mid})
	t.axis(3, t.h-1)

	y := 2
	for _, ln := range lanes {
		for _, a := range ln.agents {
			color := t.color(cmp.Or(a.name, ln.architect))
			for k, tk := range a.tickets {
				switch {
				case a.name == "":
				case k == 0:
					fill := mix(color, .26)
					t.put(1, y, strings.Repeat(" ", nw+2), style{bg: fill})
					t.put(2, y, clip(strings.ToUpper(a.name), nw), style{color, fill, true})
				default:
					t.put(nw+2, y, "└", style{fg: color})
				}
				mark, markColor := "█", color
				if tk.Status == models.StatusPlanning {
					mark = "╎"
				}
				since, st := t.since(tk)
				titleStyle := style{fg: text, bold: true}
				switch stage(tk) {
				case 1:
					markColor = amber
				case 2:
					markColor, titleStyle = mix(color, .4), style{fg: mix(text, .6)}
					since, st = since+" AGO", style{fg: mid}
				}
				t.put(nw+4, y, mark, style{fg: markColor})
				x := t.put(nw+6, y, fmt.Sprintf("#%d", tk.ID), style{fg: color, bold: true}) + 1
				t.put(x, y, clip(strings.ToUpper(tk.Title), t.x0-2-x), titleStyle)
				t.bars(y, tk, true)
				t.put(t.xn+2, y, since, st)
				y++
			}
		}
	}
	if hidden > 0 {
		t.put(nw+6, y, fmt.Sprintf("+%d MORE", hidden), style{fg: mid})
	}
	t.footer()
}

// corner is a small window with room for each title above its bar.
func (t *timeline) corner(lanes []lane, bottom int) {
	stats, gap := t.shortStats()
	t.counts(0, gap, stats)
	if t.w >= clockWidth {
		t.right(t.w-2, 0, t.now.Format("15:04"), style{fg: mid})
	}
	t.x0, t.xn = 1, t.w-3
	t.axis(3, bottom)

	nw := column(agentNames(lanes), 7, t.w/4)
	y := 2
	for _, ln := range lanes {
		for _, a := range ln.agents {
			color := t.color(cmp.Or(a.name, ln.architect))
			for _, tk := range a.tickets {
				t.put(1, y, strings.Repeat(" ", t.w-4), style{})
				idStyle, titleStyle := style{fg: color, bold: true}, style{fg: text, bold: true}
				name, share := color, .26
				if stage(tk) == 2 {
					name, share = mix(color, .6), .12
					titleStyle = style{fg: mix(text, .6)}
				}
				if a.name != "" {
					label := clip(strings.ToUpper(a.name), nw)
					t.put(1, y, " "+label+strings.Repeat(" ", nw+1-width(label)), style{name, mix(color, share), true})
				}
				x := t.put(nw+4, y, fmt.Sprintf("#%d", tk.ID), idStyle) + 1
				since, st := t.since(tk)
				t.put(x, y, clip(strings.ToUpper(tk.Title), t.w-5-width(since)-x), titleStyle)
				t.right(t.w-4, y, since, st)
				t.bars(y+1, tk, true)
				y += 3
			}
		}
	}
}

// idWidth is the width of the longest ticket number.
func idWidth(tickets []Ticket) (w int) {
	for _, t := range tickets {
		w = max(w, len(fmt.Sprintf("#%d", t.ID)))
	}
	return w
}

// flat is a small window with one line per ticket, without titles.
func (t *timeline) flat(all []Ticket, open, bottom int) {
	stats, gap := t.shortStats()
	t.counts(0, gap, stats)

	lanes, hidden := t.fit(all, open, bottom-2, 0, 0, 0)
	nw := column(agentNames(lanes), 7, t.w/5)
	t.x0, t.xn = nw+idWidth(all)+3, t.w-7
	t.axis(2, bottom)

	y := 2
	for _, ln := range lanes {
		for _, a := range ln.agents {
			color := t.color(cmp.Or(a.name, ln.architect))
			for k, tk := range a.tickets {
				switch {
				case a.name == "":
				case k == 0:
					t.put(1, y, clip(strings.ToUpper(a.name), nw), style{fg: color, bold: true})
				default:
					t.put(nw, y, "└", style{fg: color})
				}
				idStyle := style{fg: text, bold: true}
				if stage(tk) == 2 {
					idStyle.fg = mix(text, .6)
				}
				t.put(nw+2, y, fmt.Sprintf("#%d", tk.ID), idStyle)
				t.bars(y, tk, false)
				since, st := t.since(tk)
				t.right(t.w-1, y, since, st)
				y++
			}
		}
	}
	if hidden > 0 && y < bottom {
		t.put(1, y, fmt.Sprintf("+%d MORE", hidden), style{fg: mid})
	}
}

// tiny lists the tickets under the latest architect, reviews first.
func (t *timeline) tiny(all []Ticket, open, bottom int) {
	t.summary(t.architectsOf(t.group(all)))
	lanes, hidden := t.fit(all, open, bottom-1, 0, 0, 0)
	shown := all[:ticketCount(lanes)]
	ids := idWidth(all)
	t.x0, t.xn = ids+2, t.w-7

	y := 1
	for _, tk := range shown {
		color := t.color(cmp.Or(tk.Implementer, tk.Architect))
		if stage(tk) == 1 {
			color = amber
		}
		t.put(1, y, fmt.Sprintf("#%d", tk.ID), style{fg: color, bold: true})
		if t.xn >= t.x0 {
			t.put(t.xn, y, "│", style{fg: green})
		}
		t.bars(y, tk, false)
		if since, st := t.since(tk); t.w-1-width(since) > ids+1 {
			t.right(t.w-1, y, since, st)
		}
		y++
	}
	if hidden > 0 && y < bottom {
		t.put(1, y, fmt.Sprintf("+%d MORE", hidden), style{fg: mid})
	}
}
