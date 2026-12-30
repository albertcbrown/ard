---
role: engineer
status: needs-human
attempt: 1
---
The issue covers four phases: the dock pane, the event feed, the operator agent with its sandbox and budget scope, and a new `.ard/agents/` starter tree. Together that is size XL, well over the worker's diff limit and risky because of sandboxing and a new protected role tree, so no implementation plan was written. The architect's section already says the same: delivered as one PR, all four phases go in together.

## Open issues
- Proposed split, one issue per PR, chained in this order:
  1. P1 dock pane (size M): the height budget through the UI, zoom (`z`), focus key (`:` per the architect), footer and help hints, collapse and first-run hint, `ui.operator` key, goldens at 80x24, 120x40 and 160x40 plus the short terminal, with docs.
  2. P2 operator feed (size M): cursor over `state.events`, mirror subscription, `snapshot.Ring` warn and error records, redaction and neutralising, redacted `events.jsonl`, with docs.
  3. P3 agent (size L, risk high, areas security and credentials): `StageOperator`, resumed session, `notes.md`, host sandbox or Docker, scrubbed environment, the operator budget scope, and the token and private-key isolation test. Consider splitting the sandbox from the session.
  4. Starter tree (size M): the `internal/roles` embed, `initcmd`, `starterdrift`, the default `merge.protected_paths` and config `overrides` parsing for `.ard/agents/`.
- The starter-tree work and this repository's own `.ard/agents/main/` and protected-path entry touch human-owned config, which agents may not change. A maintainer must make that part by hand.
- Overlap: P1 edits `internal/ui` key, help and view files, which the open starter-dialog issue #1378 also edits. Land one before the other.
- Dependencies: the issue says the #1370 snapshot wiring must be fixed first for the status answer. It matters for P2 and P3 and is not in the open list, so check whether it has landed.
