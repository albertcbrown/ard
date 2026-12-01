---
role: lead
status: done
attempt: 1
next: [triage:engineer]
worker: engineer
---
The docs scanner found three exported methods on the HTTP client in internal/github that have no doc comments. The fix adds Go doc comments in one file and changes no behaviour, so only the engineer needs to plan it.

## Routing
- triage:engineer: list the three methods in internal/github/http.go and the comment for each, then confirm that make lint test passes.
- worker engineer: add the doc comments.

## Open issues
None.
