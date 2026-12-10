---
role: engineer
status: done
attempt: 1
---
Fixes the three errcheck lint findings in internal/cli: the version command now returns a stdout write error, and last-resort stderr writes are explicitly discarded.

## Changes
- internal/cli/cmd_version.go: return the error from Fprintf.
- internal/cli/run.go: `_, _ =` on the two stderr writes, with a comment.
- internal/cli/cli_test.go: the test handler returns the Fprint error.

## Testing
`go test ./internal/cli/...` passes; `golangci-lint run ./internal/cli/...` reports 0 issues. The full `make lint test` timed out in this environment, so it was not run to completion.

## Open issues
None.
