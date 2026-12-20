---
role: eng-review
status: done
attempt: 1
verdict: approve
---
The change adds tests for Mirror.Drop, Staleness.LastPoll and StaleAfter, the three functions the issue lists. The tests pass, and they can fail: they check present and absent items, both sides of the start time, and the 3x multiplier.

## Checks
- `go test -cover ./internal/mirror`: passes, 93.7% of statements.
- Diff coverage: the change adds only tests. Drop and LastPoll now execute, and StaleAfter is called directly.
- Lint: `make lint` printed dependency downloads and one parse error in a testdata fixture (`internal/roles/testdata/docs/skips/src/_x.go`). That file is not in the change, and I did not rerun lint to find out whether the parse error is pre-existing or what the lint exit status was. I found no lint problem in the changed files.
