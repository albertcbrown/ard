---
role: lead
status: done
attempt: 1
next: [triage:engineer]
worker: engineer
---
The docs scanner found two exported declarations in internal/prgate/checks.go that have no doc comments: the CheckState const block and the CheckState String method. The fix adds Go doc comments to one file and changes no behaviour, so only the engineer needs to plan it.

## Routing
- triage:engineer: name the two comments to add (one on the const block, one on the String method) and the `make lint test` run.
- worker engineer: add the doc comments in internal/prgate/checks.go.

## Open issues
None.
