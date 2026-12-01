---
role: lead
status: done
attempt: 1
next: [triage:engineer]
worker: engineer
---
The docs scanner found one exported const in internal/agentjob/snapshot.go without a doc comment. The fix is a comment only, with no change in behaviour, so only the engineer needs to plan it.

## Routing
- triage:engineer: settle where the comment goes (a comment on the block, or moving the exported const out of the block of unexported size limits) and how to confirm the scanner no longer reports it.
- worker engineer: adds the comment in one Go file.

## Open issues
None.
