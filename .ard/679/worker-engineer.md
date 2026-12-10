---
role: engineer
status: done
attempt: 1
---
Adds tests for the three functions the missing-tests scanner reported in internal/prwatch: Loop.TickTimeout, Loop.appID and tick.logOnce. No production code changed.

## Changes
- internal/prwatch/watch_test.go: TickTimeout check (nil and empty config give 5m) in TestLoopBasics; new TestAppIDCaches (cache hit ignores a later registry change, unknown slug returns ErrNotFound, errors are not cached); new TestLogOnce (live repeats, dry run dedupes per key, distinct keys both log).

## Testing
`go test -race ./internal/prwatch/ -cover` passes (86.3% coverage); `gofmt -l` and `go vet` on the package are clean. I did not run `make lint test`.

## Open issues
None.
