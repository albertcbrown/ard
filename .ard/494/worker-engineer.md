---
role: engineer
status: done
attempt: 1
---
Adds doc comments to the three undocumented exported DryRun methods in internal/effects, so the docs scanner findings clear. No behaviour change.

## Changes
- internal/effects/dryrun.go: doc comments on DryRun.DryRun, DryRun.MarkReady and DryRun.DeleteBranch, each starting with the method name.

## Testing
Ran gofmt -l on the package (clean), go build ./... and go test ./internal/effects; all pass. No new tests, since only comments changed. I did not run `make lint`.

## Open issues
None.
