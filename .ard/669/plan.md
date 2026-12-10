# Plan for #669

## Implementation

### Steps
1. `internal/state/jobs.go` (new): `func (s *Store) RoleDurations(ctx, k RoleKey, limit int) ([]time.Duration, error)` returning `ended_at - created_at` of the last `limit` ended, non-failed-by-limit jobs of the role, newest first (query on `jobs`, `status != 'running'`, `ended_at` not NULL, `ORDER BY ended_at DESC`). Reason: ETA median source. Add a table test next to the existing jobs tests.
2. `internal/state/usage.go`: no change. `SpendSince` is the single source for "today" and "session" (session = `SpendSince(serveStart)`) and `IssueUsage` gives the all-time per-issue total.
3. New file `internal/snapshot/eta.go`: pure helpers with an injected `now`.
   - `const etaSamples = 20, etaMinSamples = 3`.
   - `func Median(ds []time.Duration) (time.Duration, bool)`; ok=false when `len(ds) < etaMinSamples` (rendered `?`).
   - `func RunningETA(median time.Duration, ok bool, elapsed time.Duration) ETA` and `func QueuedETA(nextTick time.Time, median time.Duration, ok bool) ETA`, where `type ETA struct{ At time.Time; Known bool }`. Every rendered ETA carries the `~` mark (formatting lives with the UI slices; the data carries `Approx` semantics by being only ever an estimate).
   - `func ResumeAt(blocks []BlockView, caps []budget.Cap, resetAt time.Time) ...` for paused work: limit blocks use `BlockView.Until`; budget caps use the next 00:00 UTC (`snap.DayFrom + 24h`).
4. `internal/snapshot/snapshot.go`:
   - Add to `StateSource`: `RoleDurations(ctx, state.RoleKey, int) ([]time.Duration, error)`; update `fakeState` in `snapshot_test.go`.
   - `Sources`: add `SessionStart time.Time` (set at serve start). `Snapshot`: add `SessionFrom time.Time`.
   - `SpendView`: add `Session SpendPeriod`, `Today SpendPeriod` (same data as today's `RepoUSD`/`Roles`/`Unpriced`, keep old fields so the UI keeps building), plus per-role `RoleSpend.Session`. `type SpendPeriod struct{ Period string; USD float64; Unpriced int; Any bool }` with Period one of `session`, `today`, `total`. Session comes from a second `SpendSince(SessionStart)` call.
   - `IssueView`: add `Period string` ("total") so the figure says its period; `CostUSD` stays nil before the first priced step (UI shows `-`, never `$0`).
   - `RunningJob`: add `LiveCostUSD *float64` (nil until the first step lands; computed from `JobUsage`, which `RecordStepUsage` keeps current), `PRTitle`/`Title string` (from the job's issue title if available from state, else empty), `MedianDur time.Duration`, `MedianOK bool`, `ETA ETA`. Keep `FinishedCostUSD` as an alias until the UI slice drops it.
   - `Snapshot`: add `Queued []QueuedETA` built from `Pool.Waiting` with `QueuedETA` using the claiming loop's `TickView.Start + interval` (interval from `cfg.Intervals` per loop) plus the role median; and `Paused []PausedETA` from `Limits.Blocks` and `Spend.CappedNow`.
   - Fetch medians once per distinct (stage, role) per Take, not per job.
5. Running-row mapping fix in `runningViews` (`snapshot.go:368`): the controller stores the linked issue in `Job.Issue` and the PR in `Job.PR` (`internal/reviewer/run.go:112`). The worker must first reproduce the misattribution (review of PR #628 for issue #530 showing `#240`) with a test through `Take`, find the cause (check `internal/ui/view.go:108-115`, which shows only `r.Issue` and ignores `r.PR`, and any other writer of `state.NewJob` for review/worker jobs via `grep -rn "NewJob{" internal`), and fix it at the cause. If the cause is outside this slice (for example in a claiming loop), fix only the data and note it in the PR.
6. `internal/ui/view.go`: minimal change only so it compiles and shows PR, elapsed/timeout (`/?` when none) and live cost; the full screens belong to sibling issues of #664.
7. `internal/servecmd/snapshot.go`: set `SessionStart` from the serve start time (inject `time.Now()` at wiring).

### Network inputs
None.

### Test plan
Command: `make lint test` (targeted: `go test ./internal/snapshot ./internal/state ./internal/ui`).
- `TestMedian` (`internal/snapshot/eta_test.go`): table: 0, 2 samples -> not ok; 3 samples -> median; even count; 25 samples uses only the last 20.
- `TestRunningETA`, `TestQueuedETA` with a fake clock (`Sources.Now`) and fixture jobs: elapsed greater than median, equals, less; next tick plus median; `?` with fewer than 3 samples.
- `TestPausedResume`: limit block `Until` 07:10Z at 02:34Z gives in 4h36m; budget cap resumes at next 00:00 UTC.
- `TestSpendPeriods`: session and today totals equal `SpendSince` results for the same boundaries (real `state.Store` over fixture steps, crossing the session start); per-role split; unpriced shows nil/`-`, never 0.
- `TestLiveJobCost`: call `RecordStepUsage` and assert the running row's live cost updates; nil before the first step.
- `TestRunningRowMapping`: review job on PR 628 for issue 530 yields Issue 530, PR 628; scanner row has Issue 0.
- `internal/state`: `TestRoleDurations` ordering and limit.
- Edge: nil Config, nil State, clock before session start, jobs with `ended_at` unset.

### Risk
Low to medium. Adds a method to `snapshot.StateSource` (internal interface; fakes updated). No migrations, no protected paths, no concurrency changes beyond the existing `Taker` mutex. Per-Take query cost: one durations query per distinct role.

### Size
L (roughly 400-700 changed lines). Files: `internal/state/jobs.go`, its test, `internal/snapshot/snapshot.go`, `internal/snapshot/eta.go` (new), `internal/snapshot/eta_test.go` (new), `internal/snapshot/snapshot_test.go`, `internal/ui/view.go` and its tests/golden files under `internal/ui/testdata`, `internal/servecmd/snapshot.go`.
