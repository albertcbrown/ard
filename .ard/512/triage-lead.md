---
role: lead
status: done
attempt: 1
next: [triage:engineer]
worker: engineer
---
The docs scanner found three exported methods on the HTTP client in internal/github that have no doc comments. The fix is to add Go doc comments in one file with no change in behaviour, so only the engineer plans it.

## Routing
- triage:engineer: confirm the three declarations and write accurate doc comments that start with each method's name.
- worker engineer: add the comments in internal/github/http.go and run make lint test.

## Open issues
None.
