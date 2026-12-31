# tkt board

Live, read-only board of a project: architects, work, review and verified tickets, the queue and
the latest moves.

```
tkt board
```

The board refreshes every 3 seconds (`monitor_interval` in the project config). Quit with `q` or Ctrl-C.

See also `tkt lanes` and `tkt timeline`.

The layout follows the window size. From 120 x 40 it is the full board, designed for 180 x 50. From
90 x 22 it is the compact board: the same boxes without spacing and log, with the queue from 31 rows.
A smaller window that is at least 90 x 12 keeps three columns; any other shows one list, review first.
These last two show only the architect seen last, with the number of active ones.

| Part | Shows |
|---|---|
| Top line | Ticket counts and tokens recorded today |
| Architects | Active architect sessions, their open tickets and tokens; idle ones are dimmed |
| Work, Review, Verified | A box per ticket with its implementer; older tickets become one line |
| Queue | TODO tickets, critical first and framed in amber |
| Log | The last three moves |
| Bottom line | The ticket that has waited longest for review |

A dashed border means planning.

A `CODING` ticket shows what its implementer last said with [`tkt comment`](comment.md) since the
current work period began, and how long ago. A send-back begins a new work period.

| Ticket shows | Meaning |
|---|---|
| The comment and its age | `↩N` beside it counts the times review sent the ticket back |
| `NO NEWS 12M` | No comment in the work period, which began that long ago |
| `SENT BACK`, `SENT BACK 2` | Review sent it back once, or twice, and there is no comment since |

Older tickets that became one line show none of this. Each session keeps its own colour; only a change in the active architects changes colours.
