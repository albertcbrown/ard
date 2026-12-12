---
role: engineer
status: done
attempt: 1
---
Silences the two errcheck findings in the kimi adapter test helpers by explicitly discarding the Close error on read-only test files.

## Changes
- internal/agent/kimi/display_test.go: `defer f.Close()` became `defer func() { _ = f.Close() }()`.
- internal/agent/kimi/parse_test.go: same replacement.

## Testing
Ran `go test ./internal/agent/kimi/` (pass) and `golangci-lint run ./internal/agent/kimi/` (0 issues). I did not run the full `make lint test`. No new tests; the change is lint-only.

## Open issues
- The plan suggested `t.Cleanup` and allowed the equivalent deferred closure; I used the deferred closure, which keeps the close timing unchanged.
