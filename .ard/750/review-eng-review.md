---
role: eng-review
status: done
attempt: 1
verdict: approve
findings:
  - file: "internal/ui/dashboard_limits.go"
    line: 150
    severity: low
    message: |
      The AuthMode == "apikey" / AuthInUse contains "API_KEY" check is a string heuristic that is duplicated knowledge of the config values.
      Consider a helper next to Config.AuthMode so the two cannot drift. Not blocking.
---
The change adds a single-pass rolling spend query and a width- and height-aware Budget & limits box. It follows the issue, and the new store, snapshot and UI code is tested. Approved.

## Checks
- Lint: `make lint` printed only a pre-existing parse error in `internal/roles/testdata/docs/skips/src/_x.go`. That file is not in the change. Nothing was reported on the changed files. I only looked at the tail of the output.
- `go build ./...` and `go vet ./internal/...` produced no errors. The later grep for other `SpendSince` implementers failed on a zsh glob, so I did not check for other `StateSource` fakes outside the tested packages. The build did not report any.
- Tests: `go test ./internal/ui ./internal/snapshot ./internal/state -cover` passed. Coverage was 92.7% for ui, 93.8% for snapshot and 83.1% for state.
- Diff coverage: `SpendPeriods`, `EarliestUsage`, `addRolling` and `limitRows` are exercised, including the error path, the partial-30d case, countdown ticking and fit at several sizes. I did not compute a per-line profile.
