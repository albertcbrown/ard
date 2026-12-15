---
role: lead
status: done
attempt: 1
next: [triage:engineer]
worker: engineer
---
The lint scanner found one unused type alias in the local executor package. Nothing else in the repository refers to it, so the fix is to delete the alias and its comment in that one file. Only the engineer needs to plan it.

## Routing
- triage:engineer: confirm the alias has no users, list the deletion and the lint and test run.
- worker engineer: delete the dead code in internal/executor/local/git.go.

## Open issues
None.
