---
role: engineer
status: done
attempt: 1
---
Adds unit tests for `Mirror.Drop`, `StaleAfter` and `Staleness.LastPoll` in the mirror package, so tests now call each by name and run all of their statements. No production code changed.

## Changes
- `internal/mirror/mirror_test.go`: `TestDrop` covers removing a present item, keeping the others, and dropping an absent number as a no-op.
- `internal/mirror/stale_test.go`: `TestStaleAfter` is table-driven (30s, 10s, 0). `TestStalenessLastPoll` covers no poll, a poll before start, and a poll after start.

## Testing
- `go test -race ./internal/mirror/` passes.
- Coverage with `-coverpkg=./...` is 100% for Drop, StaleAfter and Staleness.LastPoll.
- I did not run `make lint test`. I ran gofmt on the package, and it reported nothing.

## Open issues
None.
