---
role: lead
status: done
attempt: 1
next: [triage:engineer]
worker: engineer
---
The docs scanner found three exported methods on the HTTP client in internal/github that have no doc comments. The fix is to add Go doc comments in one file, with no change in behaviour, so only the engineer needs to plan it.

## Routing
- triage:engineer: list the three methods and the doc comment each one needs, and confirm the lint and test run.
- worker engineer: add the doc comments in internal/github/http.go.

## Open issues
None.
