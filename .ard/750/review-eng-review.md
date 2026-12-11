---
role: eng-review
status: done
attempt: 1
verdict: approve
findings:
  - file: "internal/ui/dashboard_limits.go"
    line: 139
    severity: low
    message: |
      limBlocked is only 75% covered, and limStatusWord's `hit` and default branches are not exercised.
      Add a case with a family-scoped block and a `rejected` window to pin the red styling.
  - file: "internal/ui/dashboard_limits.go"
    line: 262
    severity: info
    message: |
      The n/a (API key) rule checks only AuthMode and AuthInUse. The plan already noted that the "every agent role is kimi" case is not covered, so a kimi-only setup shows `no reading yet`.
---
The change follows plan.md. A single SpendPeriods query feeds the rolling 24h, 7d and 30d figures, the partial-30d marker and the new Budget & limits layout. A query error leaves the Today figures intact, and the tests cover the core behaviour.

## Checks
- `go build ./...` passes.
- `make lint`: `go vet ./...` ran. Its only message was a parse error in `internal/roles/testdata/docs/skips/src/_x.go`, a fixture the change did not touch. The tail of the output I captured showed nothing on changed files.
- `go test -cover ./internal/state ./internal/snapshot ./internal/ui ./internal/servecmd` all pass, with coverage 83.1%, 93.8%, 92.7% and 82.4%.
- Diff coverage: dashboard_limits.go functions are 75-100% covered, and the uncovered lines are the minor branches noted in the findings. TestSpendPeriods, TestEarliestUsage and TestSpendRolling cover the plan's cases for boundaries, unpriced steps, the partial-30d marker and the error path.
- The 1 MiB cap on the diff did not cut the patch. I read the logic files (snapshot.go, usage.go, dashboard.go, dashboard_limits.go) and did not read the golden files.
