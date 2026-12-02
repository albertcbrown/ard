---
role: lead
status: done
attempt: 1
next: [triage:engineer]
worker: engineer
---
The docs scanner found that the exported const block in the stale package has no doc comment. The fix is to add a comment above that block, which touches one file and doesn't change any behaviour, so only the engineer needs to plan it.

## Routing
- triage:engineer: name the doc comment to add above the const block in internal/scanner/stale/stale.go, and confirm that `make lint test` still passes.
- worker engineer: a change to one comment in one Go file.

## Open issues
None.
