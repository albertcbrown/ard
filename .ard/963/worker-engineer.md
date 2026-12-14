---
role: engineer
status: done
attempt: 1
---
Adds an in-memory override of today's repo daily spend cap. In the Budget & limits box, `]` raises and `[` lowers it by $10, within $10 to 2x the configured cap. The claim gate, budget notice, snapshot, config screen and docs follow the effective cap. The override clears on a config change or at display-zone midnight, and config is never written.

## Changes
- internal/budget/override.go (new) and budget.go: the `Override` type and its wiring into the gate (`Denied`, `Capped`, `EffectiveRepoCap`).
- internal/servecmd: `BudgetUp`/`BudgetDown` controls with a loop wake on each change; the snapshot hook; a `wakeHook` test seam on `wiring`.
- internal/snapshot, internal/ui, internal/keymap: effective-cap fields, the dashboard box, a config-screen row, help, and the `budget_up`/`budget_down` actions.
- docs/proposal.md: runtime override, bounds and reset rules.
- Tests: override, servecmd controls, UI config row, keymap.

## Testing
`go test ./internal/budget ./internal/servecmd ./internal/ui ./internal/keymap ./internal/snapshot` all pass. I did not run `make lint`; `gofmt -l` only reports a parse error in `internal/roles/testdata/docs/skips/src/_x.go`, which this change does not touch.

## Review findings
- internal/servecmd/controls_test.go:431: fixed in part. Added tests for the config-screen row, the wake (once per change, none at a bound), the keymap registration and remap, a midnight clear in a non-UTC zone, and lowering below today's spend. Not added: the dry-run test, the override goldens at three sizes and the spend-read-failure toast.
- internal/budget/override.go:101: fixed. Stepping back to the configured cap now clears the override, with a test.
- internal/budget/override.go:179: not changed. The floor stays a plain $10 because a floor of 0 would mean no cap. A maintainer should confirm that, the 2x ceiling and the midnight clear.

## Open issues
- The dry-run case, the override goldens (80x24, 120x40, 200x60) and the spend-read-failure toast are still untested.
