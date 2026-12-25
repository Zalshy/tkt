# tkt doc

Manage long-form project documents (design notes, decisions, reviews and so on). A document is a title and a body.

`tkt doc` is for project-local documents. Built-in command/workflow reference is separate: use `tkt man` and start with `tkt man minimal`.

## Usage

```
tkt doc add "<title>" [flags]
tkt doc update <id|name> [flags]
tkt doc list [flags]
tkt doc read <id|name>
tkt doc archive <id|name>
```

## Flags

### doc add

| Flag | Type | Default | Description |
|------|------|---------|-------------|
| `--body` | string | `""` | Document body (skips `$EDITOR`) |
| `--stdin` | bool | `false` | Read the body from stdin |
| `--file` | string | `""` | Read the body from the file at this path |

### doc update

| Flag | Type | Default | Description |
|------|------|---------|-------------|
| `--title` | string | `""` | New title |
| `--body` | string | `""` | New body |
| `--stdin` | bool | `false` | Read the body from stdin |
| `--file` | string | `""` | Read the body from the file at this path |

### doc list

| Flag | Type | Default | Description |
|------|------|---------|-------------|
| `--archived` | bool | `false` | List archived documents |

### doc read

No flags beyond the global `--dir` and `--session`.

### doc archive

No flags beyond the global `--dir` and `--session`.

## Notes / Behaviour

- `doc add` takes the title as its argument: any non-empty single line. The file holds `# <title>`, an empty line and the body. A body that already starts with `# <title>` does not get a second heading; blank lines around the body are dropped.
- tkt names the file from the number and the title (`001-login-design.md`): lower-case letters a-z and digits joined by hyphens, at most 50 characters, or `doc` when nothing is left. You never write the name yourself.
- For `doc add`: `--body`, `--stdin` and `--file` are mutually exclusive. An empty body is refused.
- With none of them, `doc add` opens `$EDITOR` with the title filled in; this hangs in non-interactive contexts. Closing without a change creates nothing. A heading you change there is the title.
- `doc add` prints `created #1  "Login design"`, `doc update` prints `updated #1  "Login design"`.
- `doc update` needs an architect session and `--title`, a body (`--body`, `--stdin` or `--file`), or both; it opens no editor. A new body keeps the title, and `--title` alone keeps everything but the heading. The number and file name never change. Archived documents are refused.
- `doc read`, `doc update` and `doc archive` take the number or a part of the file name. A number is matched against document numbers first.
- `doc list` prints one line per document, `#1  Login design`. The title is the `# ` heading on the first non-empty line, or else the file name without its number.
- Documents written by older versions keep working and are not rewritten by reading or listing them; their old `Type`, `Date` and `By` lines are ordinary text, and the next new body replaces them.
- Documents are stored under `.tkt/docs/` (project-local store), not a top-level `docs/` directory.
- `doc archive` moves a document to `.tkt/docs/archived/`; it is then listed only by `doc list --archived`.

## Examples

```bash
tkt doc add "Login design" --body "Sessions expire after a day."
echo "Notes from the review." | tkt doc add "Review notes" --stdin
tkt doc add "Release plan" --file ./plan.md
tkt doc update 1 --file ./design.md
tkt doc update 1 --title "Login and sessions"
tkt doc list
tkt doc list --archived
tkt doc read release
tkt doc archive 2
```
