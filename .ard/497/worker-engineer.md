---
role: engineer
status: done
attempt: 1
---
Adds the three missing doc comments reported by the docs scanner in internal/effects. Comment-only; no code changes.

## Changes
- internal/effects/dryrun.go: doc comment on DryRun.UpdatePR.
- internal/effects/live.go: doc comments on Live.AddLabels and Live.Commit.

## Testing
Ran gofmt -l (clean), go build ./... and go test ./internal/effects; all pass. Did not run make lint or the docs scanner. No new tests, as only comments changed.

## Open issues
None.
