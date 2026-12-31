# tkt start

Open a ticket for an agent and print the prompt to give it.

## Usage

```
tkt start <id>
```

## Notes / Behaviour

- Needs an architect session. The active session stays the same.
- Creates the session `impl-<id>` with role implementer, or makes it active again. A session of that name with another role is refused.
- A `TODO` ticket moves to `IN_PROGRESS`, or to `PLANNING` if its tier is `critical`. The move is logged as made by `impl-<id>`, so you can approve its plan.
- A `PLANNING` or `IN_PROGRESS` ticket stays where it is and the prompt is printed again, so another agent can take over. Other states are refused.
- Stdout holds only the prompt: at most three lines. It has the agent read the ticket and the project rules with [`tkt brief`](brief.md), report milestones with a one-line [`tkt comment`](comment.md) and finish with `tkt advance`. For `PLANNING` it asks for a plan only, without comments.
- Warnings go to stderr and never block: open dependencies, and files shared with another ticket.
- It never touches git and runs no project commands.

## Files lines

A line in the description that starts with `Files:` holds paths, separated by commas. Several such lines add up.

```
Files: cmd/start.go, internal/state
```

`start` warns when a path equals, contains or lies inside a path of another ticket in `PLANNING`, `IN_PROGRESS` or `DONE`.

## Examples

```bash
tkt start 5
```
