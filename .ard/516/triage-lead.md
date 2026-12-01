---
role: lead
status: done
attempt: 1
next: [triage:engineer]
worker: engineer
---
The docs scanner found three exported methods on the HTTP client in internal/github with no doc comment. Adding comments is a narrow change to one file with no behaviour change, so it goes to the engineer alone.

## Routing
- triage:engineer: list the three methods and the doc comment each needs, and confirm the lint and test run.
- worker engineer: add the doc comments in internal/github/http.go.

## Open issues
None.
