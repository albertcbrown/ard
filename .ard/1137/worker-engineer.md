---
role: engineer
status: done
attempt: 1
---
Removes the redundant embedded `Fake` selector in the test racer's `AddLabels` call, clearing the staticcheck QF1008 finding.

## Changes
- internal/scanner/stale/stale_test.go: `r.Fake.AddLabels` became `r.AddLabels` in `racer.GetIssue`. The `r.Fake.GetIssue` call stays, since `r.GetIssue` would recurse.

## Testing
Ran `go test ./internal/scanner/stale/`; it passes. I did not run `make lint`.

## Open issues
None.
