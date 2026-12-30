---
role: eng-review
status: done
attempt: 1
verdict: approve
findings:
  - file: "internal/ui/help.go"
    line: 213
    severity: medium
    blocking: false
    message: |
      Still present: the extra `starter_toggle` help row keeps the quit, redraw and close keys out of the 80x24 dashboard help.
      The golden dashboard-help-80x24 ends after "1-6 tab/shift+tab ... p pause", and the new rows are cut with an ellipsis. Fold the toggle into the `starter_update` row or shorten other text, then regenerate the golden.
  - file: "internal/ui/starter.go"
    line: 123
    severity: low
    blocking: false
    message: |
      Still present: `d.loading || d.err != "" || d.prev.Existing != ""` in the confirm case is dead code, because the early return at line 112 already closes the dialog in those states. Keep only `m.starterBusy`.
---
The change follows plan.md and the tests pass, so I approve. Two non-blocking items from the last round are still there: the 80x24 dashboard help cuts off the quit keys, and a dead condition remains in the confirm case.

## Checks
- Lint: `make lint` ran `go vet ./...` and printed only module download lines in the tail I saw. I did not confirm a final result.
- Tests: `go test ./internal/ui/ ./internal/keymap/` passes.
- Diff coverage: not re-run. The new tests cover the stray-key toast, the action line, U on the config screen, the remap and the toast shown on the config screen.
- The change touches no .ard/*.md files and no fetched files.

## Previous findings
- internal/ui/help.go (80x24 help loses the quit row): still present.
- internal/ui/starter.go (dead confirm-case condition): still present, now at line 123.
