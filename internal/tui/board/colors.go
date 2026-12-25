package board

import (
	"fmt"
	"hash/fnv"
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
	"#B79CFF", "#6FB4FF", "#5FE3E0", "#FF8FB8", "#C6E86B",
	"#F0D67A", "#FFB38A", "#8FD0FF", "#D9A6FF", "#FF9C9C",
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

func hashColor(name string) int {
	h := fnv.New32a()
	h.Write([]byte(name))
	return int(h.Sum32() % uint32(len(agentColors)))
}

// assignColors gives each name the colour of its hash, or the next free one.
// Earlier groups choose first, and each group is taken in sorted order so that a
// refresh does not swap colours.
func assignColors(groups ...[]string) map[string]string {
	colors := map[string]string{}
	taken := map[int]bool{}
	for _, names := range groups {
		slices.Sort(names)
		for _, name := range names {
			if name == "" || colors[name] != "" {
				continue
			}
			if len(taken) == len(agentColors) {
				clear(taken)
			}
			i := hashColor(name)
			for taken[i] {
				i = (i + 1) % len(agentColors)
			}
			taken[i] = true
			colors[name] = agentColors[i]
		}
	}
	return colors
}
