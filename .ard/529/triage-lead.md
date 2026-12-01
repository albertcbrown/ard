---
role: lead
status: done
attempt: 1
next: [triage:engineer]
worker: engineer
---
The docs scanner found three exported methods on the test fake in internal/github/fake that have no doc comments. The fix is to add a doc comment to each method in one file, with no change in behaviour, so only the engineer needs to plan it.

## Routing
- triage:engineer: list the three doc comments to add to fake.go and confirm that make lint test still passes.
- worker engineer: comment-only edit to one Go file.

## Open issues
None.
