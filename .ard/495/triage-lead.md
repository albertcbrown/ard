---
role: lead
status: done
attempt: 1
next: [triage:engineer]
worker: engineer
---
The docs scanner found three exported methods on the dry-run effects type in internal/effects that have no doc comments. The fix is to add Go doc comments in one file, with no change to behaviour, so only the engineer needs to plan it.

## Routing
- triage:engineer: list the three comments to add in internal/effects/dryrun.go and the lint/test run that confirms them.
- worker engineer: add the doc comments.

## Open issues
None.
