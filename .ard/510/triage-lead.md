---
role: lead
status: done
attempt: 1
next: [triage:engineer]
worker: engineer
---
The docs scanner found three exported identifiers in internal/github that have no doc comments. The fix adds Go doc comments in three files and changes no behaviour, so only the engineer planner and the engineer worker are needed.

## Routing
- triage:engineer: list the three comments to add (auth.go, types.go, errors.go) and confirm that make lint test still passes.
- worker engineer: add the doc comments.

## Open issues
None.
