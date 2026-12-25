# tkt command reference

Per-command documentation with all flags, defaults, and behaviour notes.

| File | Command | Description |
|------|---------|-------------|
| [global-flags.md](global-flags.md) | (all) | Persistent flags available on every command |
| [init.md](init.md) | `tkt init` | Initialise a new tkt project in the current directory |
| [session.md](session.md) | `tkt session` | Create or end a role session |
| [new.md](new.md) | `tkt new` | Create a new ticket |
| [list.md](list.md) | `tkt list` | List tickets with optional filters |
| [show.md](show.md) | `tkt show` | Show full detail for a single ticket |
| [advance.md](advance.md) | `tkt advance` | Move a ticket to the next (or specified) state |
| [plan.md](plan.md) | `tkt plan` | Write or revise a ticket plan |
| [comment.md](comment.md) | `tkt comment` | Add a comment to a ticket without changing state |
| [depends.md](depends.md) | `tkt depends` | Add or remove ticket dependencies |
| [tier.md](tier.md) | `tkt tier` | Set the tier of a ticket |
| [edit.md](edit.md) | `tkt edit` | Correct the title or description of a TODO ticket |
| [update.md](update.md) | `tkt update` | Update ticket metadata (type, attention) |
| [log.md](log.md) | `tkt log` | Record token/tool usage against a ticket |
| [man.md](man.md) | `tkt man` | Built-in manual pages embedded in the binary; start with `tkt man minimal` |
| [start.md](start.md) | `tkt start` | Open a ticket for an agent and print its prompt |
| [stats.md](stats.md) | `tkt stats` | Show activity-based project statistics |
| [search.md](search.md) | `tkt search` | Full-text search across tickets |
| [brief.md](brief.md) | `tkt brief` | Print all an agent has to read for a ticket |
| [context.md](context.md) | `tkt context` | Manage project context entries |
| [role.md](role.md) | `tkt role` | Manage custom roles |
| [doc.md](doc.md) | `tkt doc` | Manage long-form project documents |
| [batch.md](batch.md) | `tkt batch` | Show the next executable phases |
| [cleanup.md](cleanup.md) | `tkt cleanup` | Remove stale or orphaned data |
| [archive.md](archive.md) | `tkt archive` | Archive a VERIFIED ticket |
| [monitor.md](monitor.md) | `tkt monitor` | Live terminal UI for watching ticket activity |
| [board.md](board.md) | `tkt board` | Live read-only board of architects and tickets |
| [lanes.md](lanes.md) | `tkt lanes` | Live read-only view of who works on which ticket |
| [timeline.md](timeline.md) | `tkt timeline` | Live read-only view of when each ticket was planned, worked on and reviewed |

`tkt doc` manages project-local documents. `tkt man` reads built-in manuals shipped with the binary, including compact LLM guidance via `tkt man minimal` / `tkt man llm`.
