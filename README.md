<p align="center">
  <img src="assets/tkt_logo_1.png" alt="tkt logo" width="60%"/>
</p>

A project-local CLI ticket system. Write a precise ticket, let an agent do it, and verify the work from a second session. **Built for human + AI agent collaboration.**

tkt is **LLM-CLI agnostic** — any agent that can run shell commands can drive it.

To watch a project live, `tkt board` shows the tickets and architects:

<p align="center">
  <img src="assets/tkt_board.gif" alt="tkt board showing the tickets and architects of a project" width="100%"/>
</p>

`tkt lanes` shows who is working on what:

<p align="center">
  <img src="assets/tkt_lanes.gif" alt="tkt lanes showing who is working on what" width="100%"/>
</p>

`tkt timeline` shows when each step happened:

<p align="center">
  <img src="assets/tkt_timeline.png" alt="tkt timeline showing when each step happened" width="100%"/>
</p>

All three are read-only and refresh by themselves.

## Install

```bash
go install github.com/zalshy/tkt@latest
```

Or build from source:

```bash
git clone https://github.com/zalshy/tkt
cd tkt
make build     # produces bin/tkt
make install   # installs to $GOPATH/bin
```

## Quick start

One ticket from start to end:

```bash
tkt init
tkt session --role architect
tkt new "Add a --limit flag to the export command" --description "Files: cmd/export.go, cmd/export_test.go
Add --limit N. Write at most N rows. 0 means all. A negative N is an error.
Tests: go test ./cmd"
tkt start 1     # prints the prompt to give to an agent
```

The agent reads the ticket, does the work, and moves it to `DONE`:

```bash
tkt --session impl-1 brief 1
tkt --session impl-1 advance 1 --note "flag added, tests pass"
```

The architect reads the diff, runs the tests, and verifies:

```bash
tkt advance 1 --note "diff read, tests pass"
```

tkt does not touch git and does not run your tests. Write your own rules as context entries. `tkt brief` shows them to every agent, except those `--for architect`:

```bash
tkt context add "Git" "One branch per ticket. Commit before you move it to DONE."
tkt context add "Tests" "Run the tests that the ticket names."
tkt context add "Merge" "Run the tests again before you merge." --for architect
```

`tkt list --all` shows every ticket. `tkt man minimal` is the short guide for agents.

## Roles

| Role | Does |
|---|---|
| `architect` | Writes tickets, starts them, approves plans, verifies work |
| `implementer` | Reads the brief, does the work, moves it to `DONE` |

Custom roles can be mapped to either built-in: `tkt role create security_expert --like architect` (names must match `[a-z][a-z0-9_]*` — no hyphens)

### Concurrent agents in the same project

`.tkt/session` is a single file pointer per project directory. If several agents run `tkt` in the same directory, concurrent `tkt session --role X` calls race and silently overwrite each other's effective identity. Use the global `--session <id-or-name>` flag to resolve a specific session directly from the database for one invocation, bypassing the file pointer entirely:

```bash
tkt --session <id-or-name> advance <id> --note "<note>"
```

`--session` accepts either a session's ULID or its generated name, and is additive — omit it and behavior is unchanged. See [docs/global-flags.md](docs/global-flags.md).

## Commands

> Full command reference with all flags: [docs/](docs/)

```
tkt init                            Initialise a new project
tkt session                         Show active session
tkt session --role <role>           Start a new session
tkt session --end                   End the current session
tkt new "<title>" [--description-file file.md] [--type <label>] [--attention <N>]   Create a ticket
tkt list [--json]                   List open tickets
tkt show <id> [--json]              Show a ticket with full log
tkt man [page]                      Read built-in manuals (`tkt man minimal` for LLMs)
tkt advance <id> --note/--note-file/--note-stdin  Move a ticket to the next state
tkt advance <id> --dry-run/--explain  Preflight or explain transition checks
tkt start <id>                      Open a ticket for an agent and print its prompt (architect)
tkt plan <id>                       Write or revise a ticket plan (opens $EDITOR)
tkt plan <id> --body/--stdin/--file Supply plan non-interactively
tkt comment <id> "<msg>"            Add a comment to a ticket
tkt comment <id> --body-file file.md Add shell-safe multiline comments
tkt depends <id> --on <ids>         Declare ticket dependencies
tkt tier <id> <tier>                Set ticket tier (critical|standard|low); only an architect lowers critical
tkt edit <id> [--title] [--description-file file.md]  Correct a TODO ticket (architect)
tkt update <id> [--type <label>] [--attention <N>]  Update ticket type or attention level
tkt brief <id>                      Print all an agent has to read for a ticket
tkt context readall/add/update/delete  Manage project context entries
tkt role create/list/delete         Manage custom roles
tkt doc add/update/list/read/archive  Manage documents
tkt doc add "<title>" --body/--stdin/--file  Create a document from a title and a body
tkt search <query>                  Substring search across ticket titles and descriptions
tkt log <id> --tokens/--input/--output N [--model name] [--turns N]  Record usage on a ticket
tkt stats [--window 7d] [--json]    Show activity-based project statistics
tkt archive <id>                    Archive a VERIFIED ticket (terminal state)
tkt cleanup                         Expire stale sessions and run maintenance
tkt board                           Live board of architects and tickets
tkt lanes                           Live view of who works on which ticket
tkt timeline                        Live view of when each ticket was worked on
```

## Built-in manuals

`tkt man` lists built-in reference pages embedded in the binary. Use `tkt man minimal` (or `tkt man llm`) for compact bootstrap guidance, then read specific pages such as `tkt man workflow`, `tkt man state-machine`, `tkt man advance`, or `tkt man stats`.

`tkt doc` is separate: it manages project-local long-form documents in `.tkt/docs/`.

## Ticket lifecycle

```
TODO → IN_PROGRESS → DONE → VERIFIED → ARCHIVED
TODO → PLANNING → IN_PROGRESS    (critical tickets)
```

The ticket is the plan. Say which files to change, what to do, and which tests to run. The session that moved a ticket to `DONE` cannot verify it.

### Critical tickets

A ticket of tier `critical` goes through `PLANNING` first. `tkt start` then asks the agent for a plan only. A different architect session approves it before any code is written. Only an architect may lower a ticket from `critical`.

## Stats

`tkt stats` shows activity-based project analytics: overview counts, cycle time, throughput, resource burn, and distribution by status/tier/type.

With no flags, stats analyzes the last 24 hours of activity across all ticket types and statuses. `--since` and `--until` filter by activity time, not ticket creation time.

```bash
tkt stats
tkt stats --window 7d
tkt stats --since 2026-04-01 --until 2026-04-25
tkt stats --type feature --verified
tkt stats --json
```

## Upgrading to 0.9.1

- Canceled and archived tickets no longer block the tickets that depend on them.
- Canceling a ticket names the open tickets that depend on it.
- Canceled tickets can be archived.
- The database does not change.

## Upgrading to 0.9.0

- Lanes and Board: a ticket in work shows its agent's last comment and its age, or `NO NEWS`. It no longer shows a moving bar.
- Lanes and Board: a ticket sent back by review says `SENT BACK`.
- Lanes: `NEXT` lists up to three queued tickets and marks blocked ones with `BLOCKED BY #N`.
- Lanes: verified tickets show for an hour only, to leave space for open ones.
- Lanes: small windows count only agents with an open ticket.
- The `tkt start` prompt asks agents to comment at milestones. Agents started with an older prompt show `NO NEWS` until they comment.
- The database does not change from 0.7.0.
- Coming from 0.7.0 or older: `tkt monitor` and `tkt monitor side` are gone. Use `tkt board`, `tkt lanes` or `tkt timeline`.
- Coming from 0.6.0 or older:
  - The database is upgraded on first use. A copy is kept as `.tkt/db.sqlite.v<old version>.bak`.
  - All users of one project must update together.
  - The MCP server is gone.

## Development setup

After cloning, install the pre-push Git hook (one-time per clone):

```bash
make install-hooks
```

Before each push, the hook runs the leak guard and then all tests, end-to-end tests included. The leak guard checks what is being pushed, branch and tag names included. Put words that must never be published in `.git/private-words`, one per line.

## License

MIT
