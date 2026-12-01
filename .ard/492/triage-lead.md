---
role: lead
status: done
attempt: 1
next: [triage:engineer]
worker: engineer
---
The docs scanner found three exported methods on the dry-run effects backend in internal/effects that have no doc comments. The fix only adds Go doc comments in one file and changes no behaviour, so the engineer plans it and the engineer worker writes it.

## Routing
- triage:engineer: list the three comments to add in internal/effects/dryrun.go and the lint and test run.
- worker engineer: comment-only change in a single Go file.

## Open issues
- Several other exported DryRun methods next to these (for example UpdateIssue, PinIssue, RemoveLabel, CreateLabel, UpdateLabel, CreatePR) also have no doc comment. They probably belong to other docs-scanner issues for this package. The plan should keep to the three listed findings so it does not overlap with those issues.
