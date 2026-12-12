# Plan for #751

## Implementation

### Steps

1. `internal/snapshot/snapshot.go`: add `CountEndedSince(ctx context.Context, since, until time.Time) (map[state.RoleKey]state.JobCounts, error)` to `StateSource` (`*state.Store` already has it, `internal/state/jobs.go:757`). Update every fake `StateSource` (`internal/snapshot/snapshot_test.go` and any other implementer; find with `grep -rn "EarliestUsage" internal`).
2. `internal/snapshot/snapshot.go`: add new type `RoleJobs{Stage, Role string; Done, Failed int}` and new `Snapshot.SessionJobs []RoleJobs` (sorted by stage, role). In `Take`, next to the `addSession` call (about line 420), when `!snap.SessionFrom.IsZero()` call `CountEndedSince(ctx, snap.SessionFrom, snap.TakenAt.Add(time.Second))` (the upper bound is exclusive, so include the current second), once per Take; on error call `fail("session jobs", err)`. Leave `SessionJobs` empty when `SessionFrom` is zero. No index on `jobs.ended_at` and no migration (counts are session-only, as the owner decided).
3. `internal/ui/dashboard.go`: rewrite `jobsRows(m, g)` as `jobsRows(m Model, g dashGlyphs, w, h int) []string`. Callers: `panels.jobs` (about line 580).
   - Band by inner width w: S under 34, M 34-47, L 48 and up (same as `limBand` in `dashboard_limits.go`).
   - Columns: role `stage:role` fixed 17 (L/M) or 13 (S), left-aligned, cut with `Trunc`; jobs right-aligned, with a failure count as `N!` in `redStyle`; money columns right-aligned, fixed width, two decimals.
   - L: session, 24h, 7d, 30d. M: session, 24h. S: session, 24h without the jobs column.
   - Rows: roles in `m.snap.Spend.Roles` with any period `.Any`, plus roles in `SessionJobs`. Sort by session USD desc, then 24h desc, then stage and role.
   - Cells: `-` (dimStyle) when the period is not `.Any` and nothing was recorded, or when `SessionFrom` is zero. `$0.00` is shown when the step was recorded but priced at zero. `$x+` when `Unpriced > 0`. Job cell `-` when the role has no ended job this session.
   - A role in `Spend.CappedNow` is drawn with `yellowStyle` (check the `budget.Cap` fields for the stage/role match). The header row is dim.
   - Drop order as height or width shrinks: the key line and `running now: N (see Running)` line, then 30d, then 7d, then the jobs column, then rows beyond h are folded into `+N more roles` on the last row, and 24h goes last. Session always stays. Every row must be at most w cells (use `ansi.StringWidth`/`Trunc`).
   - Empty case: a dim `no jobs or spend yet`.
   - No running-job lines.
4. `internal/ui/dashboard.go` `renderDashboard`: the Jobs title right side becomes `N jobs` (sum of Done+Failed in `SessionJobs` plus `len(m.snap.Running)`) instead of `sessCost`. Remove the `sessCost` variable if nothing else uses it. Pass `pw-2, ph-2` to `jobsRows`.
5. `internal/ui/dashfocus.go`: `boxLen(boxJobs)` returns 0 and `dashMove`/`dashEnter` treat `boxJobs` as inert (no toast, no navigation). Remove `boxJobs` from the `boxRunning, boxJobs` cases at lines about 98, 125 and 153. Keep `boxJobs` in the focus order. Update the box's footer/hint text that mentions enter for Jobs (grep `boxJobs` and the hint strings in `internal/ui/view.go`/`dashboard.go`; the `dashBox` hint arg for Jobs is currently empty, so check the help text near `view.go:320` too).
6. `internal/ui/dashboard_test.go`: add roles (spend with all periods, `SessionJobs` with a failure, an unpriced role, a job-only role) to `dashBusy` (lines 52-64) and some to `dashIdle` only if it keeps the idle golden meaningful. Regenerate goldens with the repository's `-update` flag: `go test ./internal/ui -run 'TestDashboard' -update`, then review the diffs: `dashboard-{idle,busy}-{120x40,160x45,200x60}` and `dashboard-focus-jobs-120x40`. The 200x60 case is already in `TestDashboardGolden` (line 77).
7. `docs/proposal.md` (view 1 paragraph, line 569): replace "session jobs and cost" with the per-role table (periods plus session job counts), say running jobs appear only in Running, and say that enter on Jobs does nothing for now.

### Network inputs
None.

### Test plan
Command: `make lint test` (or `go test ./internal/snapshot ./internal/ui`). No network.
- `internal/snapshot/snapshot_test.go`, fake `StateSource`: `CountEndedSince` returns two roles; `Take` fills `SessionJobs` sorted. Case: a role with only 30d spend still gets a `Spend.Roles` entry with `Last30d`. Case: `SessionFrom` zero gives empty `SessionJobs` and no `CountEndedSince` call. Case: a `CountEndedSince` error is reported through `fail` and the rest of the snapshot is intact.
- `internal/ui` (new `dashboard_jobs_test.go`), table-driven by inner width 26/41/52 and height 4/10/15, with a fixed clock (`Model.now`): no roles; one role; six roles (overflow gives `+N more roles`); long role names (cut with `…`); unpriced (`$0.82+`); zero-priced (`$0.00`) versus none (`-`); failed jobs (`1!`). Assert that money columns align, that no row is wider than the box, and that the row count is at most h.
- Title: `N jobs` counts ended plus running. Enter on Jobs with a running job does nothing and sets no toast.
- Goldens as in step 6.

### Risk
Low to medium. It touches the exported `StateSource` interface (all fakes), the dashboard layout and six or more goldens. No protected paths (`.github/`, `.ard/config.yaml`, scanners, triage, workers, reviewers), no migration, no security or concurrency impact. One extra indexless `jobs` query per one-second Take, limited to the session window.

### Size
L (about 500 to 900 changed lines, most of them goldens and tests). Files: `internal/snapshot/snapshot.go`, `internal/snapshot/snapshot_test.go` (and other `StateSource` fakes), `internal/ui/dashboard.go`, `internal/ui/dashfocus.go`, possibly `internal/ui/view.go`, `internal/ui/dashboard_test.go`, new `internal/ui/dashboard_jobs_test.go`, `internal/ui/testdata/dashboard-*.golden`, `docs/proposal.md`.
