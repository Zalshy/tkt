# tkt timeline

Live, read-only view of when each ticket was planned, worked on and reviewed: one bar per ticket,
running up to NOW.

```
tkt timeline
```

The timeline refreshes like the board (`monitor_interval` in the project config). Quit with `q` or
Ctrl-C.

See also `tkt board` and `tkt lanes`.

| Part | Shows |
|---|---|
| Bar | A part for each step: `PLAN`, `WORK` and `REVIEW`, again for every round of a ticket sent back |
| Gaps | Time waiting in the queue stays empty |
| Light | Moves along the running step only; a waiting review is amber |
| Scale | 1, 2, 4, 8 or 24 hours, the shortest that holds all open tickets |
| `◂` | The bar began before the left edge |
| Right of a bar | How long the ticket has been where it is; `▲` marks a waiting review |

All tickets in Work and Review are shown, then the verified ones that finished within the time on
screen, newest first, while there is room. They are ordered by architect, then agent; a ticket
without an agent has no name beside it, and in the tree it hangs on its architect.

## Window sizes

The first line that fits the window applies.

| Window | Shows |
|---|---|
| Under 40 wide or 9 high | Ticket number, bar and time, reviews first; above, the latest architect and `xN` |
| At least 90 x 24, all open tickets fit | A tree: architect, agent with its tokens, then each title above its bar |
| At least 90 wide | One line per ticket |
| All open tickets fit with their titles | Title above its bar |
| Otherwise | One line per ticket, without titles |

A ticket that has no room is counted by `+N MORE`: verified tickets are left out first, then work;
reviews go last.
