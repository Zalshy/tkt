# workflow

Default lifecycle:

```text
TODO -> IN_PROGRESS -> DONE -> VERIFIED -> ARCHIVED
TODO -> PLANNING -> IN_PROGRESS   (critical tier)
```

The ticket is the plan. Say which files to change, what to do, and which tests to run.

## One ticket from start to end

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

## Critical tickets

1. `tkt start <id>` moves a `critical` ticket to `PLANNING` and asks for a plan only.
2. The agent writes it with `tkt plan <id> --file plan.md`.
3. A different architect session approves it: `tkt advance <id> --note "approved"`.
4. `tkt start <id>` prints the prompt to build it.

Only an architect may lower a ticket from `critical` with `tkt tier`.

## Also

Archive verified tickets with `tkt archive <id>`. Use `tkt batch` to find tickets that are ready.
