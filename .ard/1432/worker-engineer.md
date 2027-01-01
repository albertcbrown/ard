---
role: engineer
status: done
attempt: 1
---
Bumps the direct dependency gopsutil/v4 from v4.26.11 to v4.26.12, a patch-level update.

## Changes
- go.mod, go.sum: gopsutil/v4 version and hashes updated; no other requirements changed.

## Testing
Ran `go build ./...`, `go mod verify` and `make lint test`; all pass. No new tests, as the plan specifies.

## Open issues
None.
