# tkt edit

Correct the title or description of a ticket that has not been started.

## Usage

```
tkt edit <id> [flags]
```

## Flags

| Flag | Type | Default | Description |
|------|------|---------|-------------|
| `--title` | string | `""` | New title |
| `--description` | string | `""` | New description |
| `--description-file` | string | `""` | Read the new description from a file |
| `--description-stdin` | bool | `false` | Read the new description from stdin |

## Notes / Behaviour

- Needs an architect session, and the ticket must be `TODO`.
- At least one flag is required; only one description source may be given.
- An empty title is refused. `--description ""` clears the description.
- The ticket log gets an `edited` entry naming the changed fields. Unchanged values write nothing.
- To change type or attention level, use `tkt update`.

## Examples

```bash
tkt edit 5 --title "Add retry to the import job"
tkt edit 5 --description-file ./description.md
```
