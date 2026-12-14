---
role: eng-review
status: done
attempt: 2
verdict: approve
findings:
  - file: "internal/ui/controls_test.go"
    line: 792
    severity: medium
    message: |
      plan.md asked for Budget & limits override goldens at 80x24, 120x40 and 200x60, and a help-screen check. Only a substring test at 200x60 exists (the existing help and focus goldens were updated).
      The narrow "(ovr)" branch in dashboard_limits.go:813 is never rendered by a test. Add a golden, or a substring test at 80x24, for the override box.
  - file: "internal/servecmd/controls_test.go"
    line: 503
    severity: medium
    message: |
      The plan's dry-run case for BudgetUp/Down (the in-memory gate changes and no effect is recorded) has no test. The code has no GitHub write, so the risk is low, but the case was named in plan.md. Also, the lower-bound-at-floor toast in budgetStep (the `!changed` path on BudgetDown) is only covered at the ceiling.
  - file: "internal/budget/override_test.go"
    line: 284
    severity: low
    message: |
      The comment says "Floor: $10, or spend rounded down to $10 when lower", but the code uses a plain min($10, ceiling) and never reads spend. Fix the comment. The floor differs from plan.md and the issue (the worker's reason, that a 0 cap would mean no cap, is sound); a maintainer should confirm the 2x ceiling, the $10 floor and the midnight clear.
---
The override logic, gate wiring and key handling match plan.md. The blocking findings from round 1 are fixed: the config row, keymap, wake and non-UTC midnight tests now exist, and stepping back to the configured cap clears the override. Remaining gaps are medium and non-blocking, so this is approved.

## Checks
- Lint: `make lint` output was inconclusive. Its only visible error was a parse error in `internal/roles/testdata/docs/skips/src/_x.go`, which this change does not touch. `gofmt -l internal/` listed no changed file.
- Tests: `go test ./internal/budget ./internal/servecmd ./internal/ui ./internal/keymap ./internal/snapshot` pass.
- Diff coverage: not measured. By reading, `Override`, `budgetStep`, the key handling and the config row are exercised. The narrow `(ovr)` branch and the floor branch of `budgetStep` are not.

## Previous findings
- internal/servecmd/controls_test.go (missing tests): partly resolved. The config row, wake, keymap and non-UTC midnight tests were added. Override goldens and the dry-run case are still missing, now listed as medium. The spend-read-failure case no longer applies, because the step does not read spend.
- internal/budget/override.go (stepping back to the configured cap reports an override): resolved. `Step` clears the override at `want == cfgCap`, and `TestOverrideStepBackClears` covers it.
- internal/budget/override.go (floor differs from the plan): still present as a note only. See the low finding.
