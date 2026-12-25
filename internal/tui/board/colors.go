package board

import (
	"cmp"
	"fmt"
	"slices"
	"strconv"
)

const (
	background = "#040806" // only blended with, never painted
	green      = "#7DF09A"
	mid        = "#4FA868"
	dim        = "#2C5C3B"
	amber      = "#F2A541"
	text       = "#C9F7D3"
)

// agentColors has neither the green of the screen nor the amber of alerts.
var agentColors = []string{
	"#B79CFF", "#C6E86B", "#FF8FB8", "#5FE3E0", "#FFB38A",
	"#6FB4FF", "#F0D67A", "#D9A6FF", "#8FD0FF", "#FF9C9C",
}

// mix blends share of color into the background colour.
func mix(color string, share float64) string { return blend(color, background, share) }

// blend mixes share of one colour into another.
func blend(color, into string, share float64) string {
	a, _ := strconv.ParseUint(color[1:], 16, 32)
	b, _ := strconv.ParseUint(into[1:], 16, 32)
	channel := func(shift int) int {
		return int(float64(a>>shift&0xff)*share + float64(b>>shift&0xff)*(1-share) + 0.5)
	}
	return fmt.Sprintf("#%02X%02X%02X", channel(16), channel(8), channel(0))
}

// assignColors gives the active architects the first colours. Every other name
// walks through the colours left in the order its session was created, so that
// what is on screen never changes a colour.
func assignColors(d Data) map[string]string {
	architects, names := d.Architects, slices.Clone(d.Sessions)
	// A name without a session row needs a colour too: after the sessions, by ticket.
	tickets := slices.Concat(d.Queue, d.Work, d.Review, d.Verified)
	slices.SortFunc(tickets, func(a, b Ticket) int { return cmp.Compare(a.ID, b.ID) })
	for _, t := range tickets {
		names = append(names, t.Architect, t.Implementer, t.VerifiedBy)
	}
	colors := map[string]string{}
	for i, a := range architects {
		colors[a.Name] = agentColors[i%len(agentColors)]
	}
	rest := agentColors[min(len(architects), len(agentColors)):]
	if len(rest) < 5 {
		rest = agentColors
	}
	n := 0
	for _, name := range names {
		if name != "" && colors[name] == "" {
			colors[name] = rest[n%len(rest)]
			n++
		}
	}
	return colors
}
