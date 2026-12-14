---
role: engineer
status: done
attempt: 1
---
Refreshed against main; the existing plan still holds. It rewrites the `ard serve` `--ui` help to describe the actions the UI takes and builds the `--loops` help from a new exported loop-name list in `internal/cli`, with a servecmd test that keeps it equal to the registered loops. Size S, risk low.

## Open issues
- `internal/cli` cannot import `internal/servecmd`, so the list is duplicated and guarded by a test rather than generated from the registry.
- The audit named a `notify` loop; in the code it is called `limits`, and the plan follows the code.
- No help goldens were found; the worker should re-grep before finishing.
