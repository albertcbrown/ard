---
role: lead
status: done
attempt: 1
next: [triage:engineer]
worker: engineer
---
The docs scanner found three exported methods on the HTTP client in internal/github without doc comments. The fix is to add Go doc comments in one file, with no change in behaviour, so only the engineer needs to plan it.

## Routing
- triage:engineer: confirm the three declarations in internal/github/http.go and list the doc comments to add, following Go doc-comment conventions.
- worker engineer: add the doc comments and run the configured lint and test target.

## Open issues
None.
