# tkt doc

Manage long-form project documents (design notes, ADRs, post-mortems, etc.).

`tkt doc` is for project-local documents. Built-in command/workflow reference is separate: use `tkt man` and start with `tkt man minimal`.

## Usage

```
tkt doc add <slug> [flags]
tkt doc update <id|slug> [flags]
tkt doc list [flags]
tkt doc read <id|slug>
tkt doc archive <id|slug>
```

## Flags

### doc add

| Flag | Type | Default | Description |
|------|------|---------|-------------|
| `--body` | string | `""` | Document content for non-interactive use (skips `$EDITOR` when set) |
| `--stdin` | bool | `false` | Read content from stdin |
| `--file` | string | `""` | Read content from file at path |

### doc update

| Flag | Type | Default | Description |
|------|------|---------|-------------|
| `--body` | string | `""` | New document content |
| `--stdin` | bool | `false` | Read content from stdin |
| `--file` | string | `""` | Read content from file at path |

### doc list

| Flag | Type | Default | Description |
|------|------|---------|-------------|
| `--archived` | bool | `false` | List archived documents |

### doc read

No flags beyond the global `--dir`.

### doc archive

No flags beyond the global `--dir`.

## Notes / Behaviour

- `doc add` requires a positional `<slug>` argument (e.g. `tkt doc add adr-001`). The slug is the document identifier.
- `doc update` replaces the content and keeps the number and name. It needs an architect session and exactly one of `--body`, `--stdin`, `--file`; it opens no editor. Empty text and archived documents are refused.
- `doc update` keeps the old header (title, Type, Date, By, `---`) in front of the new text, unless the new text starts with a title line of its own (`# 001 — Title`).
- `doc read`, `doc update` and `doc archive` accept either the numeric document ID or a slug substring.
- Documents are stored under `.tkt/docs/` (project-local store), not a top-level `docs/` directory.
- For `doc add`: `--body`, `--stdin`, and `--file` are mutually exclusive; providing more than one is an error.
- When none of `--body`, `--stdin`, or `--file` is set, `doc add` opens `$EDITOR` — this hangs in non-interactive contexts.
- `--archived` belongs only to `doc list`; it is not a flag on other subcommands.
- `doc archive` moves a document to an archived state; it will only appear in `doc list --archived` afterwards.

## Examples

```bash
tkt doc add adr-001 --body "Decision: use PostgreSQL for persistence."
echo "content" | tkt doc add adr-002 --stdin
tkt doc add design-notes --file ./notes.md
tkt doc update design-notes --file ./notes.md
tkt doc list
tkt doc list --archived
tkt doc read adr-001
tkt doc archive adr-001
```
