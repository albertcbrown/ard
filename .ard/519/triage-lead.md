---
role: lead
status: done
attempt: 1
next: [triage:engineer]
worker: engineer
---
The docs scanner found three exported methods on the HTTP client in internal/github with no doc comments. The fix adds Go doc comments to one file and changes no behaviour, so only the engineer needs to plan it.

## Routing
- triage:engineer: confirm what each of the three methods does and plan doc comments that start with each method's name.
- worker engineer: add the doc comments in internal/github/http.go and run the configured lint and tests.

## Open issues
None.
