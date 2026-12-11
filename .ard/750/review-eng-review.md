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
The change since the last round is a merge of main plus regenerated 200x60 goldens, and the Budget & limits box still matches the issue and is tested. Nothing blocks; the one earlier low finding is still present.

## Checks
- Lint: not re-run. The previous round's `make lint` reported only a parse error in a testdata file the change does not touch.
- Tests: `go test ./internal/ui ./internal/snapshot ./internal/state` passed at the current head.
- Diff coverage: I did not compute a per-line profile. The tests exercise `SpendPeriods`, `EarliestUsage`, `addRolling` (including the error path and partial-30d) and `limitRows` at several sizes through the goldens.

## Previous findings
- internal/ui/dashboard_limits.go (API-key heuristic): still present, now at line 227.
