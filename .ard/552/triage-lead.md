---
role: lead
status: done
attempt: 1
next: [triage:engineer]
worker: engineer
---
The docs scanner found that the exported const block of finding statuses in internal/state/scannerdb/findings.go has no doc comment. The fix is a one-line comment above the block, in one file, with no change in behaviour, so only the engineer needs to plan it.

## Routing
- triage:engineer: name the comment to add above the status const block and confirm that `make lint test` still passes.
- worker engineer: add a doc comment to the const block. Code behaviour does not change.

## Open issues
None.
