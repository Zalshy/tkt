# tkt lanes

Live, read-only view of who works on what: architects on the left, their agents, then each ticket
moving from Work through Review to Verified.

```
tkt lanes
```

Lanes refreshes like the board (`monitor_interval` in the project config). Quit with `q` or Ctrl-C.

See also `tkt board` and `tkt timeline`.
Wider windows give the tickets more room, taller ones show more verified tickets. The table below
describes a window of at least 90 x 24; see Small windows for the others.

| Part | Shows |
|---|---|
| Top line | Ticket counts |
| Architects | The architects of the tickets shown, with their agents and tickets to review |
| Agents | One box per implementer, with its tokens; a ticket without one hangs on its architect |
| Tickets | Work, Review and the newest verified ticket; the line behind one is its time in work |
| Wires | Dotted, in the agent's colour; dashed amber means waiting for review |
| Below | Older verified tickets, when there is room |
| Bottom line | The ticket that has waited longest for review, and the queue length |

A dashed border means planning. Each session has the same colour as on the board. When the boxes do
not fit, each ticket becomes one line; after that the rest is counted, reviews being cut last.

## Small windows

The first line that fits the window applies.

| Window | Shows |
|---|---|
| Under 40 wide or 9 high | One line per agent with its ticket numbers, reviews first; above, the latest architect and `xN` |
| At least 90 wide | One line per ticket, moving from Work to Verified, with straight lines |
| Open tickets fit on their own lines | A tree: architect, agent, then its tickets |
| Otherwise | The same tree with agent and ticket on one line |

A ticket in planning has a dashed bar. When there is not enough room, verified tickets are left out
first, then work, which `+N MORE` counts; reviews go last.
