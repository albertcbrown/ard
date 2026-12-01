---
role: lead
status: done
attempt: 1
next: [triage:engineer]
worker: engineer
---
The docs scanner found three exported methods in the effects package's live implementation that have no doc comments. The fix only adds Go doc comments to one file and changes no behaviour, so only the engineer needs to plan it.

## Routing
- triage:engineer: list the three methods and say what each comment should cover, and confirm that make lint test still passes.
- worker engineer: add doc comments to the three methods in internal/effects/live.go.

## Open issues
None.
