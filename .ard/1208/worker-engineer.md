---
role: engineer
status: done
attempt: 1
---
Bumps github.com/bmatcuk/doublestar/v4 from v4.10.4 to v4.10.7 to clear the scanner's outdated-dependency finding. No code change was needed.

## Changes
- go.mod, go.sum: doublestar v4.10.7 and its checksums, from `go get` and `go mod tidy`.

## Testing
`go mod verify` reports all modules verified. `make build lint test` passes, including the `internal/config` protected-path glob tests. The diff touches only go.mod and go.sum.

## Open issues
None.
