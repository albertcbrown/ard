---
role: eng-review
status: done
attempt: 2
verdict: approve
findings:
  - file: "internal/ui/view.go"
    line: 579
    severity: low
    message: |
      The new `overrun` branches in `countdown` (view.go) and `tickText` (dashboard.go:281) have no direct test.
      The controller test covers the Overrun field, but not the rendering. Add a small table case for a TickView with Active and Overrun set.
  - file: "internal/controller/scheduler.go"
    line: 140
    severity: info
    message: |
      The watchdog is correct: one warning per tick, stopped when safeTick returns, and recordOverrun is guarded by tick count and the active flag.
---
The PR now matches the narrowed scope of #1110: the 1m triage default, the `loop.overrun` watchdog with its command-center indicator, and the docs (plan steps 1, 11, 12). The defaults are applied consistently and the watchdog test covers the main behaviour. Approved.

## Checks
- `go test ./internal/controller ./internal/config ./internal/triage ./internal/ui ./internal/snapshot`: all pass.
- Lint: not re-run this round. Last round's `make lint` output showed only a parse error in an untouched testdata file.
- Diff coverage: not measured. `TestWatchdogLogsOverrunOnce` executes the added scheduler and controller lines. The UI overrun branches are untested (see the finding).
- `.ard/config.yaml` still says 15m in a comment. It is maintainer-owned, so a human should update it.

## Previous findings
- internal/triage/loop.go (mirror-only tick not implemented): no longer applicable. The owner narrowed the issue to the 1m default and the watchdog, and moved the mirror-only tick to #1171, #1172 and #1173.
- internal/triage/loop_test.go (planned mirror and tick tests missing): no longer applicable. Those tests belong to the follow-up issues.
- internal/controller/scheduler.go (watchdog looks correct): still present as an info note. The UI rendering of the overrun is now shown on both screens, but it is untested.
- internal/config/defaults.go (default applied consistently): resolved. Nothing to do, and the `.ard/config.yaml` comment is left to a maintainer.
