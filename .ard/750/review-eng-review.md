---
role: eng-review
status: done
attempt: 1
verdict: approve
findings:
  - file: "internal/ui/dashboard_limits_test.go"
    line: 78
    severity: medium
    blocking: false
    message: |
      The colour rules (yellow at 80% of the cap, red when the repo is capped, yellow/red limit bars) are never asserted.
      Tests strip ANSI, so a regression in the styling would pass. Add a case that checks the rendered row
      for the style escape codes, or compare against the unstyled row.
  - file: "internal/ui/dashboard_limits_test.go"
    line: 90
    severity: low
    blocking: false
    message: |
      The "zero reset" and "no spend" cases only check that the label is present, not the `-` they exist to prove.
      Assert the dash (and that no negative countdown appears) so the cases can fail.
  - file: "internal/snapshot/snapshot.go"
    line: 418
    severity: low
    blocking: false
    message: |
      `if err == nil` relies on `err` being the one from the `SpendSince` call (the session query's err is shadowed).
      It works but is easy to break; move `addRolling` into the `else` branch of the `SpendSince` check.
---
The change follows plan.md: one indexed SpendPeriods query, rolling 24h/7d/30d figures, a width/height-banded Budget & limits box, and regenerated goldens. Tests pass; only test-strength gaps remain, none blocking.

## Checks
- Lint: `make lint` ran; its only output was a parse error in `internal/roles/testdata/docs/skips/src/_x.go`, a file the change does not touch. Nothing was reported on changed files.
- Tests: `go test ./internal/state ./internal/snapshot ./internal/ui ./internal/servecmd` passes.
- Diff coverage: not measured with a profile. By reading, every new function has a test (TestSpendPeriods, TestEarliestUsage, TestSpendRolling, TestLimitRowsFit/Content/CountdownTicks). The colour branches are executed but not asserted.
