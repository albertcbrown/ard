---
role: engineer
status: done
attempt: 1
---
Adds doc comments to the three undocumented DryRun methods (CreateLabel, CreatePR, CreateReview), each saying the effect is recorded and not sent to GitHub.

## Changes
- internal/effects/dryrun.go: comments only, each starting with the method name. The optional neighbouring methods were left alone.

## Testing
Ran `go test ./internal/effects` (pass) and `gofmt -l` (clean). `go doc` shows the new text for DryRun.CreatePR. I did not run `make fmt lint test`.

## Open issues
None.
