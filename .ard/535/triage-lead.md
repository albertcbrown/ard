---
role: lead
status: done
attempt: 1
next: [triage:engineer]
worker: engineer
---
The docs scanner found three exported methods on the test fake in internal/github/fake that have no doc comments. The fix adds comments only, in one file, and changes no behaviour, so the engineer plan is the only one needed.

## Routing
- triage:engineer: list the three doc comments to add in internal/github/fake/fake.go and confirm that make lint test passes.
- worker engineer: add the doc comments.

## Open issues
None.
