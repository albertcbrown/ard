---
role: lead
status: done
attempt: 1
next: [triage:engineer]
worker: engineer
---
The docs scanner found three exported methods on the GitHub HTTP client in internal/github/http.go that have no doc comments. The fix only adds comments in one file and changes no behaviour, so it needs only the engineer's plan and the engineer worker.

## Routing
- triage:engineer: list the three methods and the comment each one needs, and confirm that make lint test is the check to run.
- worker engineer: add the doc comments in internal/github/http.go.

## Open issues
None.
