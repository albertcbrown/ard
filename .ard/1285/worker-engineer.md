---
role: engineer
status: done
attempt: 1
---
Explicitly discards the Close error on the read-only file in the controller-log tail helper, clearing the errcheck finding with no behaviour change.

## Changes
- internal/ui/ctllog.go: `defer f.Close()` became `defer func() { _ = f.Close() }()`.

## Testing
Ran `go test ./internal/ui`; it passes. I did not run `make lint`, so the lint result is unverified. No new tests, since behaviour is unchanged.

## Open issues
None.
