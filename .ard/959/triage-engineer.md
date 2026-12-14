---
role: engineer
status: done
attempt: 1
---
Rewrites the `ard serve` help for `--ui` so it no longer says read-only, and builds the `--loops` help from a new exported loop-name list in `internal/cli`. A servecmd test keeps that list equal to the registered loops, so it cannot drift. Size S, risk low.

## Open issues
- `internal/cli` cannot import `internal/servecmd`, so the list is duplicated and guarded by a test rather than generated from the registry.
- The audit named a `notify` loop; in the code it is called `limits`, and the plan follows the code. The audit's UI actions (approve, hold, retry, pause, run now) match the code.
- No help goldens were found; the worker should re-grep before finishing.
