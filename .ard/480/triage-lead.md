---
role: lead
status: done
attempt: 1
next: [triage:engineer]
worker: engineer
---
The docs scanner found two exported methods on ExitError in internal/cli/app.go that have no doc comments. The fix is to add two short comments to one file, with no change in behaviour, so only the engineer needs to plan it.

## Routing
- triage:engineer: confirm the two declarations and the wording of their comments, then run make lint test.
- worker engineer: add the doc comments in internal/cli/app.go.

## Open issues
None.
