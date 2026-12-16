---
role: eng-review
status: done
attempt: 1
verdict: approve
---
The change moves `error` to the last return value of the `run` closure in `TestCheckAgentImage` and updates both call sites. This fixes the ST1008 finding with no behaviour change. Approved.

## Checks
- Lint: I did not run `make lint`. `go vet ./internal/configcmd/` is clean. The staticcheck ST1008 finding was on the closure signature, which is now fixed.
- Tests: `go test ./internal/configcmd -run TestCheckAgentImage` passes.
- Diff coverage: skipped. The change only reorders return values in a test.
