# intro

`tkt` is a project-local ticket CLI for human and AI-agent collaboration.

Each project stores data in `.tkt/`. A newer `tkt` copies the database to `.tkt/db.sqlite.v<old version>.bak` before upgrading it, and an older `tkt` refuses a database made by a newer one. Work is organized as tickets, sessions, logs, context entries, and project documents.

The flow:

1. The architect writes a precise ticket: `tkt new`.
2. `tkt start <id>` prints the prompt to give to an agent.
3. The agent reads it with `tkt brief <id>`, does the work, and runs `tkt advance <id>`.
4. The architect checks the work and verifies it with `tkt advance <id>`.

`tkt board`, `tkt lanes` and `tkt timeline` are live, read-only views for people to watch. An agent must not run them: they need a terminal and do not end by themselves.

tkt does not touch git and does not run tests. The project writes its own rules with `tkt context add`. See `tkt man workflow` for a full example.

Useful pages: `minimal`, `workflow`, `board`, `lanes`, `timeline`.

`tkt man` pages are built into the binary. Project-specific long-form documents are managed separately with `tkt doc`.
