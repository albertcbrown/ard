---
role: engineer
status: done
attempt: 1
---
Adds doc comments to the three undocumented exported DryRun methods so the docs scanner findings clear. Comments only; no behaviour change.

## Changes
- internal/effects/dryrun.go: doc comments on DryRun.PinIssue, DryRun.RemoveLabel and DryRun.UpdateBranch.

## Testing
Ran gofmt (clean), `go build ./internal/effects/` and `go test ./internal/effects/`; all pass. `make lint test` and the docs scanner were not run.

## Open issues
None.
