# tkt brief

Print all an agent has to read for a ticket, in one command.

## Usage

```
tkt brief <id>
```

## Notes / Behaviour

- Plain text with Markdown headings, without colours, session details or usage numbers. Texts are printed as they were written.
- In this order: title and description, the plan, comments and send-back notes by time, then the project rules. A part without content is left out.
- The plan is the approved one, followed by the note given on approval. While the ticket is in `PLANNING` it is headed `## Plan, not approved yet`.
- Context entries [for architects](context.md) are left out.
- Only reads: needs no session and works for every role and state.
- Use [`tkt show`](show.md) for the full history.

## Examples

```bash
tkt brief 5
```
