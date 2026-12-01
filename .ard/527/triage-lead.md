---
role: lead
status: done
attempt: 1
next: [triage:engineer]
worker: engineer
---
The docs scanner found three exported methods on the test fake in internal/github/fake that have no doc comments. The fix is to add Go doc comments in one file, with no change in behaviour, so only the engineer needs to plan it.

## Routing
- triage:engineer: confirm the three declarations in internal/github/fake/fake.go and plan the doc comments and the check that the scanner no longer reports them.
- worker engineer: add the doc comments.

## Open issues
None.
