---
role: lead
status: done
attempt: 1
next: [triage:engineer]
worker: engineer
---
The docs scanner found three exported methods on the HTTP client in internal/github that have no doc comments. The fix is to add Go doc comments to one file and change no behaviour, so it only needs the engineer's plan and the engineer worker.

## Routing
- triage:engineer: confirm what each of the three methods does and write steps for accurate doc comments in internal/github/http.go.
- worker engineer: add the doc comments and run the configured lint and test targets.

## Open issues
None.
