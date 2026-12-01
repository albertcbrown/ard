---
role: lead
status: done
attempt: 1
next: [triage:engineer]
worker: engineer
---
The docs scanner found three exported methods on the HTTP client in internal/github that have no doc comments. Adding Go doc comments in one file is a narrow change with no behaviour or API change, so only the engineer needs to plan it.

## Routing
- triage:engineer: list the three methods to document in internal/github/http.go and say how to check the result (make lint test).
- worker engineer: add doc comments that start with each method's name.

## Open issues
None.
