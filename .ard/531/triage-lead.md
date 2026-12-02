---
role: lead
status: done
attempt: 1
next: [triage:engineer]
worker: engineer
---
The docs scanner found three exported methods on the GitHub test fake that have no doc comments. The fix adds doc comments in one file and changes no behaviour, so only the engineer plans it before the engineer worker makes the change.

## Routing
- triage:engineer: list the three methods in internal/github/fake/fake.go and the Go doc comment wording, and confirm `make lint test` still passes.
- worker engineer: add the doc comments.

## Open issues
None.
