---
role: engineer
status: done
attempt: 1
---
Bumps the direct dependency modernc.org/sqlite from v1.62.0 to v1.64.0, as the lts scanner reported.

## Changes
- go.mod, go.sum: sqlite version and its checksums. `go mod tidy` moved no other requirement.

## Testing
`make lint test` passed, including internal/state and internal/state/scannerdb. `CGO_ENABLED=0 make build` succeeded, so the driver is still pure Go. No code changes were needed and no tests were added.

## Open issues
- I did not read the release notes. The state tests pass on the new driver, so I found no sign of a behaviour change.
- #1295 also edits go.mod and go.sum, so a rebase may need `go mod tidy` rerun.
