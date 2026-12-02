---
role: lead
status: done
attempt: 1
next: [triage:engineer]
worker: engineer
---
The docs scanner found three exported methods on the test fake in internal/github/fake that have no doc comments: UpdateIssue, UpdateLabel and UpdateBranch. The fix is to add a doc comment above each one in a single file, with no change in behaviour, so only the engineer needs to plan it.

## Routing
- triage:engineer: list the three methods and the comment for each, and name the lint and test run that checks them.
- worker engineer: add doc comments to internal/github/fake/fake.go.

## Open issues
None.
