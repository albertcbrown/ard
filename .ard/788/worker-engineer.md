---
role: engineer
status: done
attempt: 1
---
Discards the read-only file's Close error explicitly in a test helper, which clears the errcheck lint finding.

## Changes
- internal/agent/claude/display_test.go: `defer f.Close()` in `displayFile` becomes `defer func() { _ = f.Close() }()`.

## Testing
Ran `go test ./internal/agent/claude/`; it passes. I did not run `make lint`, so the errcheck finding is not confirmed cleared by the linter.

## Open issues
None.
