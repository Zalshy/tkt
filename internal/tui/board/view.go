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
	fullWidth, fullHeight       = 120, 40
	compactWidth, compactHeight = 90, 22
	columnsWidth, columnsHeight = 90, 12
	queueHeight                 = 31 // from which the compact board shows the queue

	margin       = 6  // where the content starts; it ends as far from the right
	gap          = 3  // between columns
	minArchitect = 34 // narrowest architect box that still reads
	moreWidth    = 10 // room kept for "+N MORE"
	narrowColumn = 36 // below it the compact board shortens its labels
)

// screen is one frame being drawn.
type screen struct {
	grid
	Model
	w, h   int
	colors map[string]string
	agents map[string]string // Lanes: "N AGENTS" by architect, before any ticket is cut
}

// View draws the board in the layout that fits the window, Lanes or the timeline.
func (m Model) View() string {
	s := screen{grid: newGrid(m.width, m.height), Model: m, w: m.width, h: m.height, colors: assignColors(m.data)}
	switch {
	case m.kind == showLanes:
		s.lanesView()
	case m.kind == showTimeline:
		s.timeline()
	case s.w >= fullWidth && s.h >= fullHeight:
		s.full()
	case s.w >= compactWidth && s.h >= compactHeight:
		s.compact()
	case s.w >= columnsWidth && s.h >= columnsHeight:
		s.columns()
	default:
		s.list()
	}
	return s.String()
}

func (s screen) full() {
	s.box(1, 0, s.w-2, s.h, dim, "", false)
	s.header()
	s.architects(5, margin, gap, false)
	columns := []struct {
		title, color string
		tickets      []Ticket
	}{
		{"WORK", green, s.data.Work},
		{"REVIEW", amber, s.data.Review},
		{"VERIFIED", green, s.data.Verified},
	}
	top, height := 10, s.h-23
	for i, c := range columns {
		x, w := s.col(i, margin, gap)
		s.box(x, top, w, height, mix(c.color, .45), "", false)
		s.put(x+2, top, " "+c.title+" ", style{fg: c.color, bold: true})
		s.right(x+w-2, top, fmt.Sprintf(" %d ", len(c.tickets)), style{fg: c.color, bold: true})
		s.column(x+2, top, w-4, height, c.tickets, c.title == "VERIFIED")
	}
	y := s.h - 12
	s.put(margin, y, "QUEUE", style{fg: green, bold: true})
	s.put(margin, y+1, fmt.Sprintf("%d WAITING", len(s.data.Queue)), style{fg: mid})
	s.queue(18, y, s.w-margin, 2)
	s.log(s.h - 9)
	s.prompt(s.h - 4)
}

// color is mid for a name the history does not have, such as the empty one.
func (s screen) color(name string) string { return cmp.Or(s.colors[name], mid) }

// col returns where column i starts and how wide it is, between two margins.
func (s screen) col(i, margin, gap int) (x, w int) {
	span := s.w - 2*margin + gap
	x = margin + i*span/3
	return x, margin + (i+1)*span/3 - gap - x
}

func (s screen) header() {
	right := s.w - margin
	s.put(margin, 1, "TKT // BOARD", style{fg: green, bold: true})
	s.right(right, 1, s.now.Format("15:04:05"), style{fg: mid})

	s.counts(2, 4, append(s.stats(), stat{"TOKENS TODAY", tokens(s.data.TokensToday), green}))
	s.put(margin, 3, strings.Repeat("─", s.w-2*margin), style{fg: mid})
}

type stat struct{ label, value, color string }

// stats counts the tickets by where they are.
func (s screen) stats() []stat {
	d := s.data
	return []stat{
		{"TODO", fmt.Sprint(len(d.Queue)), green},
		{"WORK", fmt.Sprint(len(d.Work)), green},
		{"REVIEW", fmt.Sprint(len(d.Review)), amber},
		{"VERIFIED", fmt.Sprint(len(d.Verified)), green},
	}
}

// counts writes the stats centred on a row, as far as whole ones fit.
func (s screen) counts(y, gap int, stats []stat) {
	total, shown := -gap, 0
	for _, c := range stats {
		w := len(c.label) + 1 + len(c.value) + gap
		if total+w > s.w-2 {
			break
		}
		total, shown = total+w, shown+1
	}
	x := (s.w - total) / 2
	for _, c := range stats[:shown] {
		x = s.put(x, y, c.label+" ", style{fg: mid})
		x = s.put(x, y, c.value, style{fg: c.color, bold: true}) + gap
	}
}

func (s screen) architects(y, margin, gap int, compact bool) {
	all := s.data.Architects
	span := s.w - 2*margin + gap
	shown := len(all)
	if shown > 3 && shown > span/(minArchitect+gap) {
		span -= moreWidth
		shown = span / (minArchitect + gap)
	}
	end := margin
	for i, a := range all[:shown] {
		x, w := s.col(i, margin, gap)
		if len(all) > 3 {
			w = min(w, span/shown-gap)
			x = margin + i*(w+gap)
		}
		s.architect(x, y, w, a, compact && w < narrowColumn)
		end = x + w
	}
	if shown < len(all) {
		s.put(end+2, y+1, fmt.Sprintf("+%d MORE", len(all)-shown), style{fg: mid})
	}
}

// architect draws the box of an architect; short drops the words that a narrow
// box has no room for.
func (s screen) architect(x, y, w int, a Architect, short bool) {
	color := s.color(a.Name)
	idle := a.Tickets == 0
	border, fill := color, mix(color, .2)
	first, second := fmt.Sprintf("%d TICKETS", a.Tickets), fmt.Sprintf("%d TO REVIEW", a.ToReview)
	firstStyle := style{text, fill, true}
	if a.Tickets == 1 {
		first = "1 TICKET"
	}
	if idle {
		border, fill = mix(color, .55), mix(color, .08)
		first, second = "NO TICKETS", "IDLE SINCE "+age(s.now.Sub(a.LastActive))
		firstStyle = style{border, fill, false}
	}
	secondStyle := style{mix(border, .8), fill, false}
	if a.ToReview > 0 {
		secondStyle = style{amber, fill, true}
	}
	label := ""
	if a.Tokens > 0 {
		label = tokens(a.Tokens)
		if !short {
			label += " TOKENS"
		}
	}

	s.box(x, y, w, 4, border, fill, idle)
	room := w - 6 // for the name
	if !short {
		room = w - 18
		s.right(x+w-2, y, " ARCHITECT ", style{fg: mix(color, .6)})
	}
	s.put(x+2, y, " "+clip(strings.ToUpper(a.Name), room)+" ", style{fg: border, bold: true})
	s.put(x+2, y+1, clip(first, w-4), firstStyle)
	s.put(x+2, y+2, clip(second, w-5-len(label)), secondStyle)
	s.right(x+w-2, y+2, label, style{fg: mix(border, .8), bg: fill})
}

// column fills a column with ticket boxes; the older tickets that have no room
// for one become a line each, and the rest is counted.
func (s screen) column(x, top, w, h int, tickets []Ticket, verified bool) {
	const card, line = 8, 2 // rows taken, including the space below
	rows, n := h-3, len(tickets)
	cards := n
	if n*card-1 > rows {
		cards = max(1, (rows-4)/card)
	}
	var boxed, lines []Ticket
	limit := n
	if verified { // newest first, and only the newest gets a box
		cards = min(n, 1)
		boxed, lines = tickets[:cards], tickets[cards:]
		limit = max(4, (h-19)/2)
	} else { // oldest first
		boxed, lines = tickets[n-cards:], slices.Clone(tickets[:n-cards])
		slices.Reverse(lines)
	}

	y := top + 2
	for _, t := range boxed {
		s.card(x, y, w, t, false)
		y += card
	}
	last := top + h - 2
	count := len(lines)
	if slots := (last-y)/line + 1; count > slots || count > limit {
		count = min(limit, slots-1)
		s.put(x+2, min(y+count*line+1, last), fmt.Sprintf("+%d MORE", len(lines)-count), style{fg: mid})
	}
	for i, t := range lines[:count] {
		s.line(x, y+i*line, w, t)
	}
}

// card draws the box of a ticket; short is for a narrow column.
func (s screen) card(x, y, w int, t Ticket, short bool) {
	color := s.color(t.Architect)
	agent, name := color, "NO AGENT"
	if t.Implementer != "" {
		agent, name = s.color(t.Implementer), strings.ToUpper(t.Implementer)
	}
	fill, inner := mix(color, .13), mix(agent, .26)
	review := t.Status == models.StatusDone
	border, ageColor := color, color
	if review {
		border, ageColor = amber, amber
	}
	tierColor := mix(color, .65)
	if t.Tier == "critical" {
		tierColor = amber
	}

	s.box(x, y, w, 7, border, fill, t.Status == models.StatusPlanning)
	s.put(x+2, y, fmt.Sprintf(" #%d ", t.ID), style{fg: color, bold: true})
	s.right(x+w-2, y, " "+strings.ToUpper(t.Tier)+" ", style{fg: tierColor})
	since := age(t.InStep)
	s.put(x+2, y+1, clip(strings.ToUpper(t.Title), w-5-len(since)), style{text, fill, true})
	s.right(x+w-2, y+1, since, style{fg: ageColor, bg: fill})

	s.box(x+2, y+2, w-4, 4, agent, inner, false)
	label := ""
	if t.ImplementerTokens > 0 {
		label = " " + tokens(t.ImplementerTokens) + " TOKENS "
		if short {
			label = " " + tokens(t.ImplementerTokens) + " "
		}
	}
	s.put(x+4, y+2, " "+clip(name, w-10-len(label))+" ", style{agent, fill, true})
	s.right(x+w-4, y+2, label, style{fg: mix(agent, .75), bg: fill})

	tw := w - 8 // the text inside the agent's box
	state := func(line string, color string) {
		s.put(x+4, y+3, clip(line, tw), style{color, inner, true})
	}
	note := func(line string, color string) {
		s.put(x+4, y+4, clip(line, tw), style{fg: color, bg: inner})
	}
	switch t.Status {
	case models.StatusPlanning:
		state("PLANNING", text)
		s.light(x+4, y+4, tw, mix(agent, .55), inner)
	case models.StatusInProgress:
		state("CODING", text)
		s.news(x+4, y+4, tw, t, inner)
	case models.StatusDone:
		state("DONE IN "+age(t.InWork), amber)
		who := strings.ToUpper(t.Architect) + " "
		if short {
			who = ""
		}
		note("▲ "+who+"TO VERIFY", amber)
	case models.StatusVerified:
		by := " BY " + strings.ToUpper(t.VerifiedBy)
		if short {
			by = ""
		}
		state("VERIFIED"+by, text)
		note("WORK "+age(t.InWork)+"   REVIEW "+age(t.InReview), mix(agent, .8))
	}
}

// news is what a CODING ticket says: the last comment, with its age and the
// send-backs beside it, or else that it was sent back or has been silent.
func news(t Ticket) (line, tail string, st style) {
	switch {
	case t.Comment != "":
		tail = age(t.CommentAge)
		if t.SentBack > 0 {
			tail = fmt.Sprintf("↩%d %s", t.SentBack, tail)
		}
		return strings.ToUpper(t.Comment), tail, style{fg: text}
	case t.SentBack > 1:
		return fmt.Sprintf("SENT BACK %d", t.SentBack), "", style{fg: amber, bold: true}
	case t.SentBack == 1:
		return "SENT BACK", "", style{fg: amber, bold: true}
	}
	return "NO NEWS " + age(t.InStep), "", style{fg: mid}
}

// news draws the news of t in the n cells from x.
func (s screen) news(x, y, n int, t Ticket, bg string) {
	line, tail, st := news(t)
	st.bg = bg
	if tail != "" && width(tail)+2 <= n {
		s.right(x+n, y, tail, style{fg: mid, bg: bg})
		n -= width(tail) + 1
	}
	s.put(x, y, clip(line, n), st)
}

// light draws the bar of a working ticket, with a light that runs along it.
func (s screen) light(x, y, n int, color, fill string) {
	head := s.lightHead(n)
	for i := range n {
		share := .22 + .78*glow(head, i, .17)
		s.put(x+i, y, "▊", style{fg: blend(color, fill, share), bg: fill})
	}
}

// lightHead is where the light is along n cells.
func (s screen) lightHead(n int) float64 {
	const period = 24 // frames
	return float64(s.frame%period) / period * float64(n+6)
}

// glow is how bright cell i is, fading behind the head of the light.
func glow(head float64, i int, fade float64) float64 {
	if d := head - float64(i); d >= 0 {
		return max(0, 1-d*fade)
	}
	return 0
}

// line draws a ticket that has no room for a box.
func (s screen) line(x, y, w int, t Ticket) {
	color := s.color(t.Architect)
	fill := mix(color, .13)
	s.put(x, y, strings.Repeat(" ", w), style{bg: fill})
	s.put(x, y, "█", style{fg: mix(color, .7), bg: fill})
	since := age(t.InStep)
	end := x + w - 2 - len(since) // where the title and the chip must stop
	if t.Implementer != "" {
		chip := " " + clip(strings.ToUpper(t.Implementer), w/3) + " "
		end = x + w - max(6, w/5) - width(chip)
		agent := s.color(t.Implementer)
		s.put(end, y, chip, style{agent, mix(agent, .26), true})
	}
	title := s.put(x+2, y, fmt.Sprintf("#%d", t.ID), style{color, fill, true}) + 1
	s.put(title, y, clip(strings.ToUpper(t.Title), end-title-1), style{fg: mix(text, .8), bg: fill})
	s.right(x+w-1, y, since, style{fg: mix(color, .8), bg: fill})
}

// queue draws the waiting tickets as boxes from x on, as far as they fit
// before right.
func (s screen) queue(x, y, right, space int) {
	for i, t := range s.data.Queue {
		id := fmt.Sprintf("#%d", t.ID)
		title := clip(strings.ToUpper(t.Title), 40)
		w := len(id) + width(title) + 5
		room := right
		if i+1 < len(s.data.Queue) {
			room -= moreWidth
		}
		if x+w > room {
			s.put(x+2-space, y+1, fmt.Sprintf("+%d MORE", len(s.data.Queue)-i), style{fg: mid})
			return
		}
		color := dim
		if t.Tier == "critical" {
			color = amber
		}
		s.box(x, y, w, 3, color, "", false)
		s.put(x+2, y+1, id, style{fg: green, bold: true})
		s.put(x+3+len(id), y+1, title, style{fg: mid})
		x += w + space
	}
}

func (s screen) log(y int) {
	s.put(margin, y, strings.Repeat("─", s.w-2*margin), style{fg: mid})
	for i, e := range s.data.Log {
		row := y + 1 + i
		s.put(margin, row, e.At.In(s.now.Location()).Format("15:04:05"), style{fg: mid})
		s.put(16, row, clip(strings.ToUpper(e.Session), 15), style{fg: s.color(e.Session), bold: true})
		s.put(32, row, verb(e), style{fg: mid})
		s.put(42, row, clip(fmt.Sprintf("#%d %s", e.TicketID, strings.ToUpper(e.Title)), s.w-margin-42), style{fg: green})
	}
}

func verb(e Event) string {
	switch {
	case e.From == "":
		return "CREATED"
	case e.To == models.StatusPlanning:
		return "TOOK"
	case e.To == models.StatusInProgress && e.From == models.StatusDone:
		return "REJECTED"
	case e.To == models.StatusInProgress:
		return "APPROVED"
	case e.To == models.StatusDone:
		return "FINISHED"
	case e.To == models.StatusTodo:
		return "REOPENED"
	}
	return string(e.To)
}

func (s screen) prompt(y int) {
	const quit = "Q QUIT"
	s.status(margin, y, s.w-2*margin-len(quit)-6)
	x := s.put(s.w-margin-len(quit), y, "Q", style{fg: green, bold: true}) + 1
	s.put(x, y, "QUIT", style{fg: mid})
}

// status writes what needs attention, in at most room cells, and the cursor.
func (s screen) status(x, y, room int) {
	line, color := "NOTHING NEEDS ATTENTION", green
	if review := s.waiting(); len(review) > 0 {
		line = fmt.Sprintf("#%d AWAITS REVIEW", review[0].ID)
	}
	if s.err != nil {
		line, color = s.failure(), amber
	}
	x = s.put(x, y, "> "+clip(line, room)+" ", style{fg: color, bold: true})
	if s.frame%12 < 7 {
		s.put(x, y, "█", style{fg: color})
	}
}

func (s screen) failure() string { return "LOAD FAILED: " + strings.ToUpper(s.err.Error()) }

// waiting returns the tickets to review, the longest waiting first.
func (s screen) waiting() []Ticket {
	review := slices.Clone(s.data.Review)
	slices.SortStableFunc(review, func(a, b Ticket) int { return cmp.Compare(b.InStep, a.InStep) })
	return review
}

func age(d time.Duration) string {
	switch {
	case d < time.Hour:
		return fmt.Sprintf("%dM", max(0, int(d.Minutes())))
	case d < 48*time.Hour:
		return fmt.Sprintf("%dH", int(d.Hours()))
	}
	return fmt.Sprintf("%dD", int(d.Hours()/24))
}

func tokens(n int64) string {
	switch {
	case n >= 1_000_000:
		return fmt.Sprintf("%.1fM", float64(n)/1e6)
	case n >= 1000:
		return fmt.Sprintf("%dK", (n+500)/1000)
	}
	return fmt.Sprint(n)
}
