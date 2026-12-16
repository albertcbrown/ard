---
role: eng-review
status: done
attempt: 1
verdict: approve
---
The change adds only table-driven tests for Blocked, HasLabel and HasAny. Every case in plan.md's test plan is present, and the tests pass. Approved.

## Checks
- Lint: `go vet ./internal/prgate/` and `gofmt -l internal/prgate` report nothing. I did not run `make lint`.
- Tests: `go test ./internal/prgate/ -run 'TestBlocked|TestHasLabel|TestHasAny'` passes.
- Diff coverage: all three helpers are fully exercised. The change adds no production code.
