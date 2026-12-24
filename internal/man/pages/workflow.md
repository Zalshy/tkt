# workflow

Default lifecycle:

```text
TODO -> IN_PROGRESS -> DONE -> VERIFIED -> ARCHIVED
TODO -> PLANNING -> IN_PROGRESS   (critical tier)
```

Recommended flow:
1. Create ticket with `tkt new`. The ticket is the plan.
2. `standard` and `low`: start with `tkt advance <id> --note ...` (to `IN_PROGRESS`).
3. `critical`: move to `PLANNING` with the same command and write the plan with `tkt plan <id> --file plan.md`.
4. `critical`: a different architect-effective session approves with `tkt advance <id> --note ...`.
5. Implementer completes work and advances to `DONE`.
6. Architect verifies and advances to `VERIFIED`.
7. Archive verified tickets with `tkt archive <id>` when no longer active.

Use `tkt batch` to find dependency-ready tickets. Use `tkt context readall` for caveats agents must know.
