---
role: engineer
status: done
attempt: 1
---
Adds Go doc comments to the three exported DryRun methods the docs scanner reported as undocumented. Comment-only; no behaviour change.

## Changes
- internal/effects/dryrun.go: doc comments on DryRun.CreateIssue, DryRun.AddLabels and DryRun.CreateComment, each starting with the method name.

## Testing
Ran gofmt -l on the package (clean) and go test ./internal/effects/... (pass). I did not run make lint.

## Open issues
None.
