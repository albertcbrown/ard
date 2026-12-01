---
role: lead
status: done
attempt: 1
next: [triage:engineer]
worker: engineer
---
The docs scanner reported three exported methods on the HTTP client in internal/github that lack doc comments. The fix is to add Go doc comments to those methods in one file, with no behaviour change, so only the engineer plans it.

## Routing
- triage:engineer: confirm each method's behaviour and write the doc comment steps for internal/github/http.go.
- worker engineer: add the three doc comments and run make lint test.

## Open issues
None.
