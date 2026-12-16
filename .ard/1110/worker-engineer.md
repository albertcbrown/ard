---
role: engineer
status: done
attempt: 1
---
Sets the default triage interval to 1m and adds a scheduler watchdog that logs `loop.overrun` once when a tick runs past its timeout plus a 30s grace. The command center shows the overrun. This round fixes the review findings: stale docs and missing tests.

## Changes
- Config, triage loop, scheduler watchdog, `TickInfo.Overrun`, `TickView.Overrun`, UI `overrun` rendering and the docs from earlier rounds.
- `docs/proposal.md`: "every minute by default" and "triage every minute", plus a sentence on the watchdog (it reports and never cancels a tick).
- `internal/controller/controller.go`: comment on how `recordOverrun` rejects a late timer.
- Tests: `TestNoOverrunForFastTick`, `TestRecordOverrunIgnoresEndedTick`, and a check in `TestWatchdogLogsOverrunOnce` that Overrun clears after release. Also a snapshot test (`TestTickOverrunReachesView`), an `overrun` row in the UI countdown table and an overrun case in `TestTickText`.

## Testing
`go test` on `./internal/controller ./internal/snapshot ./internal/ui ./internal/config ./internal/triage` passes. gofmt is clean on the changed packages. I did not run `make lint`.

## Review findings
- docs/proposal.md:277, 549 and the watchdog sentence: fixed.
- internal/controller/scheduler_test.go:556: fixed. Added the fast-tick, UI, snapshot, Overrun-cleared and late-timer tests.
- internal/controller/controller.go:363: fixed with a comment.

## Open issues
- Overrun is a `time.Duration` (elapsed), not the bool the plan described. The UI shows `overrun <elapsed>`.
- A 1m default adds GitHub reads until the mirror-only tick lands (#1171 to #1173).
