---
role: lead
status: done
attempt: 1
next: [triage:engineer]
worker: engineer
---
The docs scanner found three exported methods on the dry-run effects type in internal/effects/dryrun.go that have no doc comments. The fix adds Go doc comments to that one file and changes no behaviour, so only the engineer plan is needed.

## Routing
- triage:engineer: list the three methods to document (UpdateIssue, UpdateIssueBody, UpdateLabel on DryRun) and the lint/test run that confirms the change.
- worker engineer: add the doc comments in internal/effects/dryrun.go.

## Open issues
- Several other exported DryRun methods in the same file (for example PinIssue, AddLabels, RemoveLabel, CreateLabel) also seem to have no doc comments. They probably belong to other docs-scanner issues for this package, so the worker should keep to the three methods listed here to avoid overlapping changes.
