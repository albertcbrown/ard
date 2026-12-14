---
role: eng-review
status: done
attempt: 1
verdict: changes
findings:
  - file: "internal/servecmd/controls_test.go"
    line: 431
    severity: high
    blocking: true
    message: |
      Several test-plan cases from plan.md and the issue's "Done when" list were not written.
      Missing: the config-screen override row (internal/ui/config.go:110, no test or golden), a dry-run
      case for BudgetUp/Down, the wake being called once per change and not at a bound, the
      keymap test for budget_up/budget_down being registered and remappable, the Budget & limits override
      goldens at 80x24/120x40/200x60 (only one substring assertion exists), a midnight clear in a
      non-UTC zone, the floor-with-spend case, and the spend-read-failure toast. The worker's report admits
      the dry-run and golden gaps. Add these tests; at minimum the config row, the wake and the keymap cases.
  - file: "internal/budget/override.go"
    line: 101
    severity: medium
    message: |
      Stepping back to the configured value (for example $50 -> $60 -> $50) leaves usd=50 with base=50,
      so Active reports an override. The box then shows "(override, config $50)" at the configured cap,
      and the log says reason=key. Clear the override when want == cfgCap, and add a test.
  - file: "internal/budget/override.go"
    line: 179
    severity: low
    message: |
      The floor is a plain $10, not "min($10, today's spend rounded down to $10)" as plan.md and the issue say.
      The worker explained why (a floor of 0 would mean no cap), and the choice is reasonable. A maintainer
      should confirm it. The same goes for the 2x ceiling and the midnight clear.
---
The override logic, gate wiring and key handling follow plan.md and the tests that exist pass. It needs changes because several planned tests (config screen, dry run, wake, keymap, override goldens) are missing, and stepping back to the configured cap still reports an override.

## Checks
- Lint: `make lint` output was inconclusive here. The visible tail was a parse error in `internal/roles/testdata/docs/skips/src/_x.go`, a file this change does not touch. I treated that as pre-existing.
- Tests: `go test ./internal/budget ./internal/servecmd ./internal/ui ./internal/keymap ./internal/snapshot` all pass.
- Diff coverage: not measured. By reading, the config-screen row (internal/ui/config.go:110-116) and the `budgetStep` bound/no-config branches are the added code with no test exercising them. `TestBudgetKeys` covers the no-config branch and the ceiling.
