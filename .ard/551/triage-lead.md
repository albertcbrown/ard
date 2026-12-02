---
role: lead
status: done
attempt: 1
next: [triage:engineer]
worker: engineer
---
The docs scanner found two exported declaration blocks in the state package with no doc comment: the error variables in store.go and the job status constants in jobs.go. The fix adds two Go doc comments and changes no behaviour, so only the engineer needs to plan it.

## Routing
- triage:engineer: write the two doc comments to add, one above each block, and the test run.
- worker engineer: comment-only change in internal/state/store.go and internal/state/jobs.go.

## Open issues
None.
