---
role: engineer
status: done
attempt: 1
---
Replaces `first.Sub(time.Now())` with `time.Until(first)` in `TestNextAtCountsDown`, fixing staticcheck S1024 with no behaviour change.

## Changes
- internal/controller/scheduler_test.go: two calls (lines 421, 426) now use `time.Until`.

## Testing
Ran `go test ./internal/controller -run TestNextAtCountsDown`; passes. Did not run `make lint`.

## Open issues
None.
