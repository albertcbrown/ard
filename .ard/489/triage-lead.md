---
role: lead
status: done
attempt: 1
next: [triage:engineer]
worker: engineer
---
The docs scanner found three exported methods in internal/config/errors.go with no doc comments. The fix is to add a Go doc comment to each one, with no change in behaviour, so only the engineer needs to plan it.

## Routing
- triage:engineer: list the three methods (Error.Error, Errors.Error, Errors.Unwrap) and confirm that make lint test still passes.
- worker engineer: add the doc comments in one file.

## Open issues
None.
