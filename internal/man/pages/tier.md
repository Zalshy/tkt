# tkt tier

Set the tier of a ticket.

## Usage

```
tkt tier <id> <tier>
```

## Flags

No flags beyond the global `--dir`.

## Notes / Behaviour

- `<tier>` is a positional argument; valid values are `critical`, `standard`, and `low`.
- Tier affects scheduling priority in `tkt batch`: critical tickets surface first.
- `critical` tickets need an approved plan: they cannot advance from `TODO` straight to `IN_PROGRESS`.
- Only an architect session may lower a ticket from `critical` to `standard` or `low`; a refusal changes nothing. All other tier changes are open to everyone and need no session.
- The default tier for new tickets is `standard` (set at creation with `tkt new --tier`).

## Examples

```bash
tkt tier 5 critical
tkt tier 12 low
tkt tier 8 standard
```
