---
role: engineer
status: done
attempt: 1
---
Records the real timer deadline and backoff flag for every loop in the scheduler, carries them through the snapshot, and replaces the "last tick" text in the UI's Next tick section with a countdown (`in 3:12`, `now`, `running`, `paused`, `backoff 9m`).

## Changes
- controller.go: `TickInfo` gains `NextAt`, `Backoff` and `Active`; new `recordNext`; `recordTickStart` clears `NextAt` so a wake or running tick shows no deadline; `Ticks()` fills `Active`.
- scheduler.go: `run` records `time.Now().Add(wait)` just before arming each timer, with `Backoff` set when consecutive errors reach the backoff threshold. All loops use this runner, so housekeeping loops are covered.
- snapshot.go: `TickView` carries `NextAt`, `Backoff`, `Active`. Paused state already existed as `Snapshot.Pause`.
- view.go: new `countdown` helper, computed against the snapshot time; loop lines show `next <countdown>`.
- Tests and golden: scheduler, snapshot and UI tests; `160x50.golden` regenerated.

## Testing
`go test ./internal/controller ./internal/snapshot ./internal/ui` and `go vet` on them pass. New tests: `TestNextAtCountsDown`, `TestWakeResetsNextAt`, `TestBackoffSetsNextAtAndFlag`, `TestRateLimitNextAt` (synctest fake clock), the snapshot passthrough check, and a `TestCountdown` table. The full `go test ./...` and `make lint` did not finish within the sandbox time limit (first run was downloading modules), so they were not run.

## Open issues
- `make lint test` was not run in full. `gofmt -l internal` reports only a pre-existing testdata fixture that is not valid Go.
- A zero deadline shows as `now`, including before a loop's first schedule.
