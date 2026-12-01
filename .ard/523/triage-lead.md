---
role: lead
status: done
attempt: 1
next: [triage:engineer]
worker: engineer
---
The docs scanner found three missing doc comments in internal/github: two Error methods in errors.go and one exported const block in types.go. This is a narrow change that only adds comments, so only the engineer planner is needed, and the engineer worker will make the change.

## Routing
- triage:engineer: list the three declarations to document and confirm that make lint test passes.
- worker engineer: add the Go doc comments, with no change in behaviour.

## Open issues
None.
