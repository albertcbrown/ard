---
role: engineer
status: done
attempt: 1
---
Bumps the direct dependency charm.land/bubbletea/v2 from v2.3.0 to v2.4.1. No code changes were needed.

## Changes
- go.mod, go.sum: bubbletea v2.4.1 via `go get` and `go mod tidy`. Hashes were written by the go tool, not by hand.

## Testing
`make build` succeeded. `make lint test` passed, including all internal/ui tests, with no assertions changed. No new tests were added.

## Open issues
None.
