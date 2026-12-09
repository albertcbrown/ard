---
role: engineer
status: done
attempt: 1
---
Adds doc comments to the three undocumented exported methods the docs scanner reported in internal/scanner. Comment-only; no behaviour change.

## Changes
- internal/scanner/finding.go: doc comments for DecodeError.Error and DecodeErrors.Error.
- internal/scanner/loop.go: doc comments for Loop.Claims (worded to match controller.Loop: a loop that writes to GitHub is skipped while paused), and also Name and Interval; gofmt split the aligned one-liners into separate declarations.

## Testing
Ran gofmt, go vet and go test on ./internal/scanner; all pass. Did not run the full make lint test.

## Open issues
None.
