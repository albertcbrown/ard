---
role: lead
status: done
attempt: 1
next: [triage:engineer]
worker: engineer
---
The docs scanner flagged three exported methods in internal/effects that lack doc comments. The fix only adds Go doc comments, with no change in behaviour, so the engineer plans it and then implements it.

## Routing
- triage:engineer: confirm the three declarations, set the comment wording, and use make lint test to check the change.
- worker engineer: add doc comments to DryRun.UpdatePR in internal/effects/dryrun.go and to Live.AddLabels and Live.Commit in internal/effects/live.go.

## Open issues
None.
