---
role: lead
status: done
attempt: 1
next: [triage:engineer]
worker: engineer
---
The docs scanner found two exported const blocks in internal/config/types.go that have no doc comments: the Kind constants and the Route constants. The fix is to add a comment above each block. It touches one file and changes no behaviour, so only the engineer needs to plan it.

## Routing
- triage:engineer: write the two block comments and confirm `make lint test` still passes.
- worker engineer: comment-only edit in internal/config/types.go.

## Open issues
None.
