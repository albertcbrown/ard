---
role: eng-review
status: done
attempt: 1
verdict: approve
findings:
  - file: "internal/ui/dashboard_limits.go"
    line: 227
    severity: low
    message: |
      The `AuthMode == "apikey"` / `AuthInUse` contains `API_KEY` check is a string heuristic that duplicates knowledge of the config values.
      Consider a helper next to Config.AuthMode so the two cannot drift. Not blocking.
---
The rolling-spend query and the rebuilt Budget & limits box match the issue and are tested. Nothing blocks; the one earlier low finding is still present.

## Checks
- Lint: `make lint` printed only a parse error in `internal/roles/testdata/docs/skips/src/_x.go`. That file is not in the change, so nothing was reported on the changed files.
- Tests: `go test ./internal/ui ./internal/snapshot ./internal/state` passed.
- Diff coverage: I did not compute a per-line profile. The tests exercise `SpendPeriods`, `EarliestUsage`, `addRolling` (including the error path and partial-30d) and `limitRows` at several sizes through the goldens.
- `docs/proposal.md-e` is tracked in the repo but is not in this diff; it came from main.

## Previous findings
- internal/ui/dashboard_limits.go (API-key heuristic): still present, now at line 227.
