# Plan for #782

## Implementation

### Steps
1. `internal/snapshot/snapshot.go`: add a `FinishedView` type (new: `Issue int`, `State string`, `Jobs int`, `CostUSD *float64`, `EndedAt time.Time`) and a `Snapshot.Finished []FinishedView` field (new), documented as the Done column's rolling 24h set, newest first. Add const `DoneWindow = 24 * time.Hour` (new). Leave `IssueView`, `DayFrom`, `EndedSince(snap.DayFrom)` and `SpendSince(snap.DayFrom)` untouched: budget "today" and the other views keep the display-zone day.
2. `internal/snapshot/snapshot.go` (`Take`, near line 470): query `t.s.State.EndedSince(ctx, now.Add(-DoneWindow))` (existing method, `internal/state/jobs.go:743`, `ended_at >= since`, so exactly 24h is in, older is out) and build `snap.Finished` with a new `Taker.finishedViews(ctx, running, ended24, fail)`. It reuses the grouping and cost-cache logic of `issueViews` (`snapshot.go:654`); factor the shared part out rather than copying. An issue is included when its latest job (by `UpdatedAt`) has ended `done` within the window, and its `EndedAt` is that job's `EndedAt`. An issue with a running job is not Done. Sort by `EndedAt` descending, then issue number.
3. `internal/ui/stages.go:28-29`: rename `stageNames[stDone]` to `"Done · 24h"` and `stageShort[stDone]` to `"24h"` (the narrow strip reads it at line 887; the column title goes through `sectionTitle` at line 746).
4. `internal/ui/stages.go:~340` (the `for _, x := range s.Issues` loop that fills `cols[stDone]`): loop over `s.Finished` instead. Set `State` to `remaining(s.TakenAt.Sub(x.EndedAt)) + " ago"` (the shared formatter from #738, `internal/ui/eta.go:14`), keep `Cost: x.CostUSD` and `Why` showing the job count, last job and finish time via `absTime`. The status field cap is 16, so `1d 3h ago` fits. Cards are already newest first from step 2; do not re-sort.
5. `docs/proposal.md:576`: replace "Done · today" with "Done · 24h" and add a sentence: the column lists work that finished in the last 24 hours, rolling from the snapshot time, newest first, each card showing `2h 5m ago` and its cost; the narrow strip label is `24h`. Check `grep -n "Done · today\|Done (today)" docs/ internal/` for any other mention (including `internal/ui/stages_test.go:98`) and update it.
6. Tests and goldens (see below); regenerate `internal/ui/testdata/stages-*-busy.golden` with the existing `-update` flag in `internal/ui/stages_test.go`, then review the diff by eye.

### Network inputs
None.

### Test plan
Command: `make lint test` (`go vet`, `gofmt -l`, `go test ./...`). No network.
- `internal/snapshot/snapshot_test.go`, `TestFinishedWindow` (table, fixed clock, a real temp state store as the other tests use): jobs ended at now-23h59m (in), now-24h (in, boundary), now-24h01m (out), a clock set just after midnight so the in-window job ended the previous calendar day (in), and an old job crossing midnight (out). Expect `Finished` to hold the right issues, newest first.
- Same file: an issue whose latest job failed or is running is not in `Finished`; an issue whose earlier job is done but latest failed is out. `IssueView`s and `DayFrom` still use the display-zone day (the existing tests must stay green unchanged).
- `internal/ui/stages_test.go`: a table on `buildStages`/the column builder with `Finished` at 59m, 2h, 23h59m: expect order, `State` text (`59m 0s ago`, `2h 0m ago`), cost, and the column name `Done · 24h`. Update the old title assertions.
- Goldens: the existing `stages-80x24`, `120x40`, `160x45`, `200x60` busy goldens regenerated; the 80x24 one covers the narrow `24h` strip label. Fixed `TakenAt` in `stagesModel`.
- Edge cases: no finished work (`nothing` placeholder); a nil cost (`-`); a finish time in the future by clock skew (clamped to `0s ago` by `remaining`).

### Risk
Low. No protected paths (`.github/`, `.ard/config.yaml`, etc.) are touched. `Snapshot` gains a field, which is additive. No migration, no concurrency change beyond the existing cost cache, which the shared helper keeps under `t.mu`. Budget spend keeps using `DayFrom`.

### Size
M (about 150 to 250 changed lines, mostly goldens and tests). Files: `internal/snapshot/snapshot.go`, `internal/snapshot/snapshot_test.go`, `internal/ui/stages.go`, `internal/ui/stages_test.go`, `internal/ui/testdata/stages-{80x24,120x40,160x45,200x60}-busy.golden`, `docs/proposal.md`.
