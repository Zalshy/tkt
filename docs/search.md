# tkt search

Full-text search across ticket titles, descriptions, plans and comments.

## Usage

```
tkt search <query> [flags]
```

## Flags

| Flag | Type | Default | Description |
|------|------|---------|-------------|
| `--title` | bool | `false` | Restrict search to title only |
| `--all` | bool | `false` | Include CANCELED and ARCHIVED tickets in results |
| `--status` | string | `""` | Filter results to a specific status (`TODO`, `PLANNING`, `IN_PROGRESS`, `DONE`, `VERIFIED`, `CANCELED`, `ARCHIVED`) |

## Notes / Behaviour

- `<query>` is a required positional argument; quote multi-word queries.
- By default searches titles, descriptions, plans and comments; `--title` narrows to title only.
- By default excludes CANCELED and ARCHIVED tickets; `--all` includes them.
- `--status` and `--all` can be combined.

## Examples

```bash
tkt search "login bug"
tkt search oauth --title
tkt search cache --status IN_PROGRESS
tkt search refactor --all
```
