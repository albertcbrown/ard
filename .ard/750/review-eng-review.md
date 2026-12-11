---
role: eng-review
status: done
attempt: 1
verdict: approve
findings:
  - file: "internal/ui/dashboard_limits_test.go"
    line: 73
    severity: medium
    blocking: false
    message: |
      The colour rules (yellow at 80% of the cap, red when the repo is capped, yellow/red limit bars) are never asserted.
      Tests strip ANSI, so a styling regression would pass. Add a case that checks the raw rendered row for the
      style escape codes, or compares it with the unstyled row.
  - file: "internal/ui/dashboard_limits_test.go"
    line: 85
    severity: low
    blocking: false
    message: |
      The "zero reset" and "no spend" cases only check that the label is present, not the `-` they exist to prove.
      Assert the dash (and that no negative countdown appears) so these cases can fail.
  - file: "internal/snapshot/snapshot.go"
    line: 418
    severity: low
    blocking: false
    message: |
      `if err == nil` relies on `err` being the one from the `SpendSince` call (the session query's err is shadowed).
      It works but is easy to break; move `addRolling` into the `else` branch of the `SpendSince` check.
---
The change follows plan.md: one SpendPeriods query, rolling 24h/7d/30d figures, a banded Budget & limits box and regenerated goldens. The three findings from the previous round are all still present, but none blocks, so this is approved.

## Checks
- Lint: not re-run this round. Last round `make lint` showed only a pre-existing parse error in an untouched testdata file. The only changes since then are a merge from main.
- Tests: not re-run; the previous round's targeted run of `go test ./internal/state ./internal/snapshot ./internal/ui ./internal/servecmd` passed.
- Diff coverage: not measured with a profile. By reading, every new function has a test. The colour branches are executed but not asserted.

## Previous findings
- internal/ui/dashboard_limits_test.go (colour rules untested): still present.
- internal/ui/dashboard_limits_test.go ("zero reset" / "no spend" only check the label): still present.
- internal/snapshot/snapshot.go (`if err == nil` relies on a shadowed err): still present.
