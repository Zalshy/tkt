# tkt advance

Move a ticket to the next state (or a specified target state).

## Usage

```
tkt advance <id[,id...]> --note "<note>" [flags]
```

## Flags

| Flag | Type | Default | Description |
|------|------|---------|-------------|
| `--note` | string | `""` | Required note for real transitions (must be non-empty) |
| `--note-file` | string | `""` | Read transition note from file |
| `--note-stdin` | bool | `false` | Read transition note from stdin |
| `--to` | string | `""` | Target state: `TODO`, `PLANNING`, `IN_PROGRESS`, `DONE`, `VERIFIED`, `CANCELED`, `ARCHIVED`; default: natural next state |
| `--force` | bool | `false` | Override role/isolation checks (violation will be recorded in the log for real transitions) |
| `--dry-run` | bool | `false` | Check transition without changing state or writing a log row; note is optional |
| `--explain` | bool | `false` | Explain why transition is allowed or blocked without changing state or writing a log row; note is optional |

## Notes / Behaviour

- Several tickets can be given at once, separated by commas. Each is handled on its own with the same note.
- A successful transition prints one line per ticket (`#5  TODO → IN_PROGRESS`), plus one warning line if dependencies are open. A refused ticket prints one line with the reason, and the exit code is non-zero.
- `--note` is required on real transitions; `--dry-run` and `--explain` do not require a note because they do not write a log row.
- Use exactly one note source: `--note`, `--note-file`, or `--note-stdin`.
- Prefer file/stdin for multiline markdown so backticks, `$()`, and quotes are preserved by the shell.
- Ticket lifecycle: `TODO → IN_PROGRESS → DONE → VERIFIED → ARCHIVED`; `critical` tickets go `TODO → PLANNING → IN_PROGRESS`.
- The natural next state of a `TODO` ticket is `PLANNING` for `critical` tier, `IN_PROGRESS` for `standard` and `low`. `--to PLANNING` works for every tier.
- `TODO → IN_PROGRESS` is open to any role, but refused for `critical` tickets (`--force` overrides and is recorded).
- `PLANNING → IN_PROGRESS` requires a plan to be submitted first (`tkt plan`).
- `PLANNING → IN_PROGRESS` requires a different session than the one that wrote the plan (isolation rule).
- `IN_PROGRESS → DONE` requires implementer role.
- `DONE → IN_PROGRESS` sends a ticket back and requires architect role.
- `DONE → VERIFIED` requires architect role and a different session than the one that moved the ticket to `DONE`.
- `--dry-run` prints whether the transition would advance or be blocked; it never changes ticket status and never writes a transition log row.
- `--explain` prints current state, target state, allowed/blocked result, plan guard details when relevant, and manual hints (`tkt man advance`, `tkt man state-machine`).
- `--dry-run` and `--explain` cannot be used together.
- `--force` bypasses role, isolation and tier checks but permanently records a violation in the audit log for real transitions. In dry-run/explain mode, it shows force effect without writing.
- `--to` can target any valid state; use with care since skipping states may violate workflow rules.
- `TODO`, `PLANNING` and `IN_PROGRESS` tickets can be moved to `CANCELED`; `CANCELED → TODO` reopens one.
- A canceled ticket can also be archived (`CANCELED → ARCHIVED`).
- Canceling a ticket lists the open tickets that depend on it directly, so you can check they still make sense. It never refuses. See `tkt man depends` for what blocks.

## Examples

```bash
tkt advance 5 --note "picking this up"
tkt advance 5 --note "implementation complete"
tkt advance 5,6,7 --note "diff read, tests pass"
tkt advance 5 --note-file transition-note.md
tkt advance 5 --note-stdin < transition-note.md
tkt advance 5 --to CANCELED --note "out of scope"
tkt advance 5 --dry-run
tkt advance 5 --explain --to IN_PROGRESS
tkt advance 5 --to IN_PROGRESS --note "plan approved" --force
tkt advance 5 --session architect-01 --note "plan approved"
```
