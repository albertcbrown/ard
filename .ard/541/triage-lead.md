---
role: lead
status: done
attempt: 1
next: [triage:engineer]
worker: engineer
---
The docs scanner found two exported const blocks in internal/intake/intake.go, the Outcome values and the Reason values, that have no doc comment. The fix is a doc comment above each block in one file, with no behaviour change, so it needs only the engineer.

## Routing
- triage:engineer: confirm the two const blocks and plan block-level doc comments that begin with the first constant's name, as Go doc conventions require.
- worker engineer: add the comments and run `make lint test`.

## Open issues
None.
