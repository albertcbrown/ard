---
role: lead
status: done
attempt: 1
next: [triage:engineer]
worker: engineer
---
The docs scanner found three exported items in internal/github that have no doc comments: two methods on RepoMovedError and one const block. Adding Go doc comments is a narrow change that leaves behaviour alone, so only the engineer needs to plan it.

## Routing
- triage:engineer: list the three declarations in internal/github/errors.go and internal/github/types.go, and confirm that the lint and test run passes.
- worker engineer: add the doc comments. Code behaviour does not change.

## Open issues
None.
