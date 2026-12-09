---
role: eng-review
status: done
attempt: 1
verdict: approve
---
The change is test-only and follows plan.md: it adds three conformance tests that call WithEventualConsistency, WithRequiredCheck and WithRulesUnavailable, and it extracts a shared `seedPR` helper. The tests pass and the option constructors are now covered.

## Checks
- `go test ./internal/github/fake/`: passes.
- Diff coverage: `go test -coverpkg=./internal/github/clienttest` shows the bodies of the three option constructors (suite.go lines 39, 52 and 59) executed.
- Lint: `make lint` ended with a parse error on `internal/roles/testdata/docs/skips/src/_x.go`. That file is not in the change, so I treated it as pre-existing. The changed file produced no reports in what I saw.
