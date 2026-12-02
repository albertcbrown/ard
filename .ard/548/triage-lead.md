---
role: lead
status: done
attempt: 1
next: [triage:engineer]
worker: engineer
---
The docs scanner found three exported methods on the stale closer with no doc comments: Name, Interval and Tick. The fix is to add doc comments in one file and change no behaviour, so only the engineer plans it.

## Routing
- triage:engineer: list the three doc comments to add in internal/scanner/stale/stale.go and confirm that make lint test still passes.
- worker engineer: adds the comments only, with no code change.

## Open issues
None.
