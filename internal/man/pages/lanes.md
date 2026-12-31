# tkt lanes

Live, read-only view of who works on what: architects on the left, their agents, then each ticket
moving from Work through Review to Verified.

```
tkt lanes
```

Lanes refreshes like the board (`monitor_interval` in the project config). Quit with `q` or Ctrl-C.

See also `tkt board` and `tkt timeline`.
Wider windows give the tickets more room, taller ones leave room for the recent
and queued tickets. The table below
describes a window of at least 90 x 24; see Small windows for the others.

| Part | Shows |
|---|---|
| Top line | Ticket counts |
| Architects | The architects of the tickets shown, with their agents and tickets to review |
| Agents | One box per implementer, with its tokens; a ticket without one hangs on its architect |
| Tickets | Work and Review; the line behind one is its time in work |
| Wires | Dotted, in the agent's colour; dashed amber means waiting for review |
| Below | A dim line for each recent ticket, then `NEXT` with up to 3 queued tickets, when there is room |
| Bottom line | The ticket that has waited longest for review, and the queue length |

A dashed border means planning. In the boxes, a `CODING` ticket shows the implementer's last comment,
`NO NEWS` or `SENT BACK`, as on the [board](board.md); one-line and small layouts do not. In `NEXT`,
`BLOCKED BY #N` marks a ticket whose dependency is still open (see `tkt man depends`). Each session has the same colour as on the board. When the boxes do
not fit, each ticket becomes one line; after that the rest is counted, reviews being cut last.
When space is short, `NEXT` goes first, then recent tickets, then work.

Recent tickets are those verified less than 1 hour ago, newest first, at most 3. Older ones only
show in the counts.

## Small windows

The first line that fits the window applies. Small windows show only the newest recent ticket. As in
large ones, `N AGENTS` counts the agents with an open ticket. The tree's `+N VERIFIED` counts the
verified tickets not drawn.

| Window | Shows |
|---|---|
| Under 40 wide or 9 high | One line per agent with its ticket numbers, reviews first; above, the latest architect and `xN` |
| At least 90 wide | One line per ticket, moving from Work to Verified, with straight lines |
| Open tickets fit on their own lines | A tree: architect, agent, then its tickets |
| Otherwise | The same tree with agent and ticket on one line |

A ticket in planning has a dashed bar. When there is not enough room, recent tickets are left out
first, then work, which `+N MORE` counts; reviews go last.
