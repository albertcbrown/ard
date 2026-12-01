---
role: lead
status: done
attempt: 1
next: [triage:engineer]
worker: engineer
---
The docs scanner found three exported methods on the HTTP client in internal/github that have no doc comments. The fix is to add Go doc comments to one file, with no change in behaviour, so only the engineer needs to plan it.

## Routing
- triage:engineer: confirm the three declarations in internal/github/http.go and describe what each comment should say.
- worker engineer: add the doc comments and run make lint test.

## Open issues
None.
