# tkt list

List tickets with optional filters and sort order.

## Usage

```
tkt list [flags]
```

## Flags

| Flag | Type | Default | Description |
|------|------|---------|-------------|
| `--status` | string | `""` | Filter by status: `TODO`, `PLANNING`, `IN_PROGRESS`, `DONE`, `VERIFIED`, `CANCELED`, `ARCHIVED` |
| `--limit` | int | `10` | Maximum number of tickets to show |
| `--all` | bool | `false` | Show every ticket, including VERIFIED, ARCHIVED, CANCELED and soft-deleted |
| `--verified` | bool | `false` | Include VERIFIED tickets |
| `--archived` | bool | `false` | Include ARCHIVED tickets |
| `--sort` | string | `updated` | Sort order: `updated` or `id` |
| `--ready` | bool | `false` | Show only tickets with no unresolved dependencies |
| `--json` | bool | `false` | Output machine-readable JSON with tickets, filters, and pagination |

## Notes / Behaviour

- Default output omits CANCELED, VERIFIED, and ARCHIVED tickets. `--verified` and `--archived` add those statuses; `--all` shows everything.
- `--limit` defaults to 10; always pass `--all` (or a large `--limit`) when you need to see every ticket.
- `--all` overrides `--limit` and includes every ticket regardless of status.
- `--status` shows exactly the tickets with that status, with or without `--all`.
- `--ready` and `--status` can be combined to narrow results further.
- Sort by `id` lists tickets in creation order; `updated` (default) lists most-recently-modified first.
- `--json` outputs an object with `tickets`, `filters`, and `pagination` (`limit`, `all`, `has_more`) for scripts and LLM tools.

## Examples

```bash
tkt list
tkt list --all
tkt list --status IN_PROGRESS
tkt list --ready --sort id
tkt list --json
tkt list --verified --archived --limit 50
```
