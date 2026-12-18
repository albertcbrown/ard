---
role: engineer
status: done
attempt: 1
---
Bumps the direct dependency golang.org/x/sys from v0.50.0 to v0.51.0, as reported by the lts scanner.

## Changes
- go.mod: golang.org/x/sys v0.51.0.
- go.sum: checksums for v0.51.0 replace the v0.50.0 ones, written by the Go toolchain.

## Testing
Ran `go get golang.org/x/sys@v0.51.0`, `go mod tidy`, `make build lint test` (all pass) and `go mod verify` (all modules verified). No other modules changed.

## Open issues
None.
