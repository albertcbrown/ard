---
role: lead
status: done
attempt: 1
next: [triage:engineer]
worker: engineer
---
The docs scanner found two exported names in internal/redact with no doc comment: the const block that starts with DefaultMaxBytes, and the Gitleaks function. The fix adds Go doc comments to two files in one package and changes no behaviour, so only the engineer needs to plan it.

## Routing
- triage:engineer: write the doc comments for internal/redact/redact.go and internal/redact/gitleaks.go and give the test command (make lint test).
- worker engineer: add the doc comments only, with no change to code.

## Open issues
None.
