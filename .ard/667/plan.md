# Plan for #667

## Implementation

### Steps
1. `internal/controller/controller.go`: add `NextAt time.Time` (real timer deadline; zero before the first schedule) and `Backoff bool` (last wait came from the error backoff) to `TickInfo`. Add `func (c *Controller) recordNext(loop string, at time.Time, backoff bool)` (new) that sets both under `c.mu`, like `recordTickEnd`. Keep the `Ticks()` copy semantics.
2. `internal/controller/scheduler.go`: change `nextWait(err error) time.Duration` to also report backoff (`r.errs >= backoffAfter`), e.g. `(time.Duration, bool)`; update its three callers in `tick`. In `run`, record the deadline when a timer is armed: before the initial loop, `r.c.recordNext(name, time.Now().Add(wait), false)`; in the loop, after `wait = r.tick(...)` returns, call `recordNext(name, time.Now().Add(wait), backoff)`, so the value is the exact `time.NewTimer(wait)` deadline (jitter, backoff and rate-limit floor included). Simplest: `tick` returns `(wait, backoff)` and `run` records it just before creating the timer. On a wake (`r.wake` case) the timer is abandoned; the next `tick` start must reset `NextAt` to zero via `recordTickStart` (set `t.NextAt = time.Time{}`, `t.Backoff` kept until the end), so a wake resets the countdown and a running tick shows no deadline.
3. `internal/snapshot/snapshot.go`: add `NextAt time.Time` and `Backoff bool` to `TickView` (line ~90) and copy them at line ~254. Also expose per-loop `Active` and paused state if not already in the snapshot (check `Snapshot` for existing pause/active fields and reuse them; `Controller.PauseStates()` already exists) so views can derive `in 3:12`, `now`, `running`, `paused`, `backoff 9m`.
4. `internal/ui/view.go`: add a helper `countdown(t TickView, running, paused bool, now time.Time) string` (new): running -> `running`; paused -> `paused`; `NextAt` zero or `<= now` -> `now`; else `in m:ss` (or `backoff 9m` when `Backoff`). Replace the "Next tick" block (line ~140) so each loop line shows the countdown instead of `last HH:MM:SS`, keeping `ticks N` and `err:`. Use the snapshot's generation time for `now`, not `time.Now()`, so golden output is stable. Rename heading as appropriate and keep `Trunc(l, w)`.
5. Regenerate `internal/ui/testdata/160x50.golden` (use the repo's golden update flag; see `internal/ui/ui_test.go`) and set `NextAt` in the fixture at `ui_test.go:53`.

### Network inputs
None.

### Test plan
Run `make lint test`. Use `testing/synctest` as `TestBackoff` does in `internal/controller/scheduler_test.go`.
- `TestNextAtCountsDown` (scheduler_test.go): fixed rand, 5m interval; after the first tick `NextAt - now` equals the interval times jitter; after `time.Sleep(1m)` the remaining value is 1m smaller while `NextAt` is unchanged.
- `TestWakeResetsNextAt`: wake the loop with `WakeLoops`; while the tick runs `NextAt` is zero; after it ends `NextAt` is a fresh deadline (new value, not the old one).
- `TestBackoffSetsNextAtAndFlag`: erroring tick; errors 1-2 give `Backoff == false`, error 3 gives `Backoff == true` and `NextAt - end` of 10m for a 5m interval, then 15m cap; success clears `Backoff`.
- `TestRateLimitNextAt`: rate-limit error pushes `NextAt` to reset time.
- Snapshot test (`snapshot_test.go`): `TickInfo` NextAt/Backoff reach `TickView`.
- UI tests (`ui_test.go`): `countdown` table: running, paused, past deadline -> `now`, `in 3:12`, `backoff 9m`, zero NextAt; golden file.
- Edge: no tick yet (zero NextAt), clamped interval, config never loaded (`MinInterval`).

### Risk
Low. Internal data plumbing under the controller mutex; no public CLI interface or migration. No protected paths (.github/, .ard/) touched. Care: `NextAt` is written from the loop goroutine and read via `Ticks()`, so keep all writes under `c.mu`.

### Size
M. Files: internal/controller/controller.go, internal/controller/scheduler.go, internal/controller/scheduler_test.go, internal/snapshot/snapshot.go, internal/snapshot/snapshot_test.go, internal/ui/view.go, internal/ui/ui_test.go, internal/ui/testdata/160x50.golden.
