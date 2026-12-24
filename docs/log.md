# tkt log

Record token and tool usage against a ticket.

## Usage

```
tkt log <id>[,<id>...] --tokens <n> [flags]
tkt log <id>[,<id>...] --input <n> --output <n> [flags]
```

## Flags

| Flag | Type | Default | Description |
|------|------|---------|-------------|
| `--tokens` | int | `0` | Total tokens used (required without `--input` or `--output`) |
| `--input` | int | | Input tokens of all turns, also those read from a cache (optional) |
| `--output` | int | | Output tokens of all turns (optional) |
| `--turns` | int | | Number of turns (optional) |
| `--model` | string | `""` | Model that did the work (optional) |
| `--for` | string | `implementer` | Whose work it was: `implementer` or `architect` |
| `--tools` | int | `0` | Number of tool calls (optional) |
| `--duration` | int | `0` | Duration in seconds (optional) |
| `--agent` | string | `""` | Agent role (optional) |
| `--label` | string | `""` | Free annotation (optional) |

## Notes / Behaviour

- `--tokens` is needed only when neither `--input` nor `--output` is given. The total is then their sum, or the one that is given. The total must be greater than 0.
- A total given together with both `--input` and `--output` must be their sum.
- `--input` counts all input tokens of all turns, also those read from a cache: what an agent is sent again on every turn.
- Negative numbers are refused.
- A value that is not given is stored as not known, which is not the same as 0.
- `--turns`, `--input`, `--output` and `--model` feed `Cost per ticket` in `tkt stats`.
- Log entries are visible in `tkt show` output under the token usage summary.
- Multiple log entries can be added to a single ticket over its lifetime.

## Examples

```bash
tkt log 5 --tokens 4200
tkt log 5 --tokens 8500 --tools 23 --duration 180 --agent implementer --label "refactor pass"
tkt log 5 --model small-model --turns 12 --input 180000 --output 6000
tkt log 5 --for architect --model large-model --turns 3 --input 40000 --output 1500
```
