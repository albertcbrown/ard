---
role: eng-review
status: done
attempt: 1
verdict: approve
findings:
  - file: "internal/worker/conflict_round_test.go"
    line: 295
    severity: medium
    blocking: false
    message: |
      The worker-side test plan case is only half written: plan.md asks for a conflict round where main edited plan.md and costs and the agent resolves it and ends done, plus a variant where the agent also edits plan.md and stays needs-human.
      Only the MainTip propagation is tested here. The closeout table test covers the guard itself, so this is not blocking. Consider adding the end-to-end variant.
  - file: "internal/closeout/prepare.go"
    line: 94
    severity: low
    blocking: false
    message: |
      plan.md says a BaseFile error fails closed "except a context error". Here every error, context cancellation included, is returned wrapped. That is the safe behaviour, but it differs slightly from the plan.
      Also, no test checks that a MainTip survives a Resume or JSON round trip of WorkerResult, though plan.md listed one. The field is a plain omitempty string, so the risk is small.
---
The change matches plan.md. MainTip is recorded from the controller's own fetch, validated as a 40-character hex id, and a path is skipped only on byte equality with main. Read errors fail closed, and the role file is never skipped. The gaps are non-blocking test gaps. Approved.

## Checks
- Tests: `go test ./internal/closeout ./internal/worker` passes.
- Lint: `make lint` reports only `internal/roles/testdata/docs/skips/src/_x.go:3:8: expected ')', found 'EOF'`. That file is deliberately malformed test data and is not part of this change. Nothing was reported on the changed files.
- Diff coverage: no coverage profile was run. Reading the tests, the skip, delete-skip, error, malformed-tip, no-tip and many-paths branches of `collect` are all exercised.
