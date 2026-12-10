---
role: engineer
status: done
attempt: 1
---
Adds an `n` key to the command center's Next tick box. On a loop row it wakes that loop now; on a scanner row it asks `Run scanner <name> now? [y/N]` and, on `y`, forces that scanner to run once on the next scanners tick.

## Changes
- internal/scanner/loop.go: a mutex-guarded one-shot force set, `Loop.Force(name)` (refuses unknown or not-ready scanners), taken and cleared by `Tick`. A forced scanner is due regardless of `every`, sorts first and logs `scanner.forced`. The pause, limits, engine readiness and `max_open` gates still apply.
- internal/snapshot: `ScannerView` list (`Snapshot.Scanners`) from config, with an optional `Sources.ScannerLast` last-run source.
- internal/servecmd: `runnow.go` (`runNowFn`, `forceScanner`), the scanners loop kept in the wiring, `ScannerLast` wired from the scanner stores, `runNow` passed to the UI like `approve`.
- internal/ui: Next tick box is selectable and the scanners row expands into scanner rows; `n`, the y/N prompt, toast, footer and help text.
- docs/proposal.md: view 1 keys, the Observability key list and the scanner schedule.
- Tests: scanner loop, snapshot, servecmd and UI tests. New goldens for the scanner rows and the prompt; the tick-focus and help goldens were regenerated.

## Testing
`make lint test` passes (go vet notes an existing unparsable fixture under internal/roles/testdata, which is not from this change). Added tests: forced not-due run once, due scanner no double run, built-in, unknown and not-ready errors, pause holds and the force is consumed; run-now wiring; UI prompt/confirm/cancel, loop without a prompt, scanners row hint, inert cases, error toast, edge cases; snapshot scanner views.

## Open issues
- `n` in the timeline (view 4) is not wired: its rows are issues, not loops or scanners, so there is nothing to run there.
- The scanner force is checked against the config of the latest scanners tick, so before the first tick `Force` returns `no scanner config loaded yet`.
- The tick box shows scanner rows only when the snapshot has them; the box scrolls to keep the selection visible.
