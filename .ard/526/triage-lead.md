---
role: lead
status: done
attempt: 1
next: [triage:engineer]
worker: engineer
---
The docs scanner found three exported methods on the GitHub fake in internal/github/fake that have no doc comments. The fix is to add Go doc comments to one file, with no change in behaviour, so only the engineer needs to plan it.

## Routing
- triage:engineer: confirm the three declarations in internal/github/fake/fake.go and plan the doc comments and the lint/test run.
- worker engineer: add doc comments that start with each method's name.

## Open issues
None.
