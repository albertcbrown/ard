---
role: lead
status: done
attempt: 1
next: [triage:engineer]
worker: engineer
---
The docs scanner found three exported methods on DryRun in internal/effects that have no doc comments. The fix adds Go doc comments to one file and changes no behaviour, so only the engineer needs to plan it.

## Routing
- triage:engineer: list the three methods in internal/effects/dryrun.go and the doc comment each one needs, then the lint and test run.
- worker engineer: add the comments only. Nothing else changes.

## Open issues
None.
