# tkt lanes

Live, read-only view of who works on what: architects on the left, their agents, then each ticket
moving from Work through Review to Verified.

```
tkt lanes
```

Lanes refreshes like the board (`monitor_interval` in the project config). Quit with `q` or Ctrl-C.
It needs a window of at least 90 x 24; wider windows give the tickets more room, taller ones show
more verified tickets.

| Part | Shows |
|---|---|
| Top line | Ticket counts |
| Architects | The architects of the tickets shown, with their agents and tickets to review |
| Agents | One box per implementer, with its tokens; a ticket without one hangs on its architect |
| Tickets | Work, Review and the newest verified ticket; the line behind one is its time in work |
| Wires | Dots travel while work goes on; dashed amber means waiting for review |
| Below | Older verified tickets, when there is room |
| Bottom line | The ticket that has waited longest for review, and the queue length |

A dashed border means planning. Each session has the same colour as on the board. When the boxes do
not fit, each ticket becomes one line; after that the rest is counted, reviews being cut last.
