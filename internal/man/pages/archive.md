# tkt archive

Archive VERIFIED or CANCELED tickets, moving them out of the active view.

## Usage

```
tkt archive <id[,id...]>
```

## Flags

No flags beyond the global `--dir` and `--session`.

## Notes / Behaviour

- Several tickets can be given at once, separated by commas. Each is handled on its own.
- Only VERIFIED or CANCELED tickets can be archived; attempting to archive an open ticket is an error. `ARCHIVED` is final.
- Archiving unblocks nothing: a closed dependency already does not block (see `tkt man depends`).
- Archived tickets are hidden from `tkt list` by default; use `tkt list --archived` to include them.
- Archiving is not deletion — data is preserved and still searchable via `tkt search --all`.
- The lifecycle paths are: `... → VERIFIED → ARCHIVED` and `... → CANCELED → ARCHIVED`.

## Examples

```bash
tkt archive 42
tkt archive 43,44,45
tkt --dir /path/to/project archive 7
```
