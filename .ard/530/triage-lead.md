---
role: lead
status: done
attempt: 1
next: [triage:engineer]
worker: engineer
---
The docs scanner found three exported methods on the GitHub test fake that have no doc comments. The fix is to add a doc comment to each method in one file, with no change in behaviour, so only the engineer needs to plan it.

## Routing
- triage:engineer: list the three methods in internal/github/fake/fake.go and the checks to run.
- worker engineer: add a Go doc comment to each method.

## Open issues
None.
