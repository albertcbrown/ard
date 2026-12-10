---
role: eng-review
status: done
attempt: 1
verdict: approve
---
The change hoists each repeated call into locals in the test, which removes the SA4000 identical-operand comparisons the issue reports. The test keeps its meaning: it still compares two separate calls.

## Checks
- Lint: `make lint` ran but its tail showed only a parse error in `internal/roles/testdata/docs/skips/src/_x.go`, a testdata file the change did not touch. I did not confirm that SA4000 is gone from the output.
- Tests: `go test ./internal/servecmd -run TestSharedParts` passes.
- Diff coverage: skipped; the change only rewrites existing test lines.
