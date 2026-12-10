---
role: engineer
status: done
attempt: 1
---
Keeps the child helper's lock reachable in a package-level variable in the controller lock test, so a GC in the child cannot finalize the file and drop the flock while the child is alive.

## Changes
- internal/controller/lock_unix_test.go: new package-level `helperLock`; the `TestMain` helper branch stores the acquired lock in it instead of discarding it.

## Testing
Ran `go test ./internal/controller/ -run TestLockDiesWithProcess -count=200`, plain and with `GOGC=1`; both pass. gofmt is clean. I did not run `make lint test`.

## Open issues
None.
