# Plan for #1226

## Implementation

### Steps
1. `internal/state/scannerdb/migrations/0004_run_counts.sql` (new): `ALTER TABLE runs ADD COLUMN created INTEGER; ALTER TABLE runs ADD COLUMN held INTEGER;`. Both nullable, so old rows stay NULL. Follow the style of `0003_run_job_id.sql`.
2. `internal/state/scannerdb/runs.go`: add `Created, Held *int` to `Run`. Append `created, held` to `runCols`. Update `scanRun` (scan into `sql.NullInt64`, then convert to `*int`) and `RecordRun` (insert nil as NULL). Update `db_test.go` if it pins the schema version.
3. `internal/scanner/pipeline.go`: in `Pipeline.Run`, add a `grouped bool` that is set true just before `PlanGroups` (step 5). In the `record` closure, set `Created`/`Held` to `&res.Created`/`&res.OverBudget` copies only when `grouped`; otherwise leave nil. The backpressure and global-cap drops (around line 284) never set it, so they record NULL. Add exported `SyntheticOpen(ctx context.Context, store Store) (int, error)`, which wraps `Snapshot.syntheticOpen`, for the dry-run open count (new).
4. `internal/snapshot/snapshot.go`: add `LastOutcome string, MaxOpen, Open int` to `ScannerView`. Change `Sources.ScannerLast` to `func(ctx, name) (time.Time, string, bool)` and update the call at ~line 496. Compute `Open` from `t.s.Mirror` (open, not PR, label `labels.Scanner(name)`), plus synthetic open under dry-run. Take `MaxOpen` from `config.Role`. Update `snapshot_test.go` (~line 460) and add cases for the new fields.
5. `internal/servecmd/snapshot.go` (~line 59): return the outcome from the newest recorded run, using the existing last-run accessor in `scannerdb`.
6. `internal/ui/scannerpage.go`: extend `ScannerFacts` with `MaxOpen, Open, OpenFindings, Created7d, Created30d, HeldRuns int`, `HeldSince, BacklogAt time.Time`, `Backlog *int` and `GlobalCap bool`. Add `Held int` to `ScannerRunRow`. In `scannerFactLines`, add the `Held` (only while held), `Filed` and `Backlog` lines after `Spend`, as the issue specifies. In `scannerRunLines`, add `held N` after `filed` when N > 0. Pass every string through `Clean`/`Trunc` and keep each row exactly as wide as its box.
7. `internal/servecmd/scannerinfo.go` (`scannerInfoSource.Scanner`): fill the new facts from the run rows it already loads.
   - Held streak: count consecutive newest recorded runs whose outcome is `dropped_backpressure` or `dropped_global_cap`. `HeldSince` is the oldest run in the streak.
   - Created7d/30d: sum `Created`, treating NULL as 0.
   - Backlog: use the newest run with outcome in {ok, error, scan_failed, timeout} and a non-NULL `Held`. If none exists, `Backlog` is nil.
   - OpenFindings: count `open` findings on issues that are open now.
   Extract the streak and backlog logic into small pure functions so they can be table-tested.
8. `internal/ui/dashboard.go`: add an `open bool` to `scannerLayout` and an `open` column in `cols`, `scannerRow` and the header row in `tickRows`. It is 5 cells wide, shows `M/X`, and values that do not fit are cut with `…`. Replace the age in `last` with `full`/`cap` in `warnStyle` when `LastOutcome` is `dropped_backpressure`/`dropped_global_cap`. Drop columns in this order when narrow: `every`, then `open`, then shorten the name. `last` and `next` always stay.
9. `internal/ui/help.go`: add one line on the scanner page help explaining `full`/`cap`.
10. Regenerate goldens with the repo's update flag (`go test ./internal/ui -update`), after checking the flag name in `calm_test.go`/`dashboard_test.go`. Add `dashboard-scanner-held-80x24`, `dashboard-scanner-held-120x40`, `scanner-page-held-80x24` and `scanner-page-held-120x40`. Review the diff: existing dashboard and runnow goldens may change only by the new `open` column.
11. Docs:
    - `docs/proposal.md`: scanner step 5 (~line 222) says the held count is stored in `runs.held` and `created` in `runs.created`. The scanner page paragraph (~line 602) describes `Held`, `Filed`, `Backlog` and the row marker.
    - `docs/site/command-center.md` (~line 49): describe `open` and `full`/`cap`.
    - `docs/site/command-center/issue-and-job-pages.md`: add a "Held scanners" section next to "Failing scanners".

### Network inputs
None.

### Test plan
Command: `make lint test`.
- `internal/state/scannerdb/db_test.go`, migration: open a DB at version 0003 (build it from migrations 0001–0003 with a seeded row), migrate, and read the old row. Expect NULL `created`/`held`. A round trip of non-NULL values also works.
- `internal/scanner/pipeline_test.go`:
  - Budget 1 with 3 new ungrouped findings: the run records `created=1, held=2`.
  - A `dropped_backpressure` run records NULL for both.
  - A `dropped_global_cap` run records NULL for both.
  - A run that fails before grouping records NULL.
- `internal/snapshot/snapshot_test.go`: `Open` counts only open, non-PR issues with the scanner's label. `LastOutcome` and `MaxOpen` are set. The dry-run synthetic count is added.
- `internal/servecmd`, table-driven, covering:
  - Held streak: no runs, one held run, three held runs after an `ok` run, a global-cap run.
  - `Created` windows at 7d and 30d with NULL treated as 0.
  - Backlog: `none`, `unknown`, and the newest scanning run with a non-NULL `held` being used.
- `internal/ui/scanner_layout_test.go`, one table case per width step: `every` dropped first, then `open`, then the name shortened. `full` is visible at 80 columns. An `ok` run clears the marker. A `dropped_no_slot` or `skipped` outcome leaves it, so the cases include held-then-skipped.
- Goldens as in step 10. An escape-sequence scanner name or issue title is cleaned (extend the existing `lts\x07` case).
- Edge cases: `max_open` 0 or very large (cut with `…`); an open count above `max_open`.

### Risk
Low. The controller gains one write of two integers per run, through a nullable migration, and there is no behaviour change in backpressure or budgets. There is one schema migration. The snapshot adds an O(open issues) mirror scan per scanner per tick. Golden churn is the main practical risk. `internal/scanner/pipeline.go` and `internal/ui` overlap open plans #1219 and #1220, so merge conflicts are possible but should be small. No `merge.protected_paths` entries are touched (`.github/`, CODEOWNERS, CLAUDE.md, AGENTS.md, `.claude/`).

### Size
M to L, estimated at 600–1,200 changed lines including four new goldens, under the 3,000-line limit. Files:
- `internal/state/scannerdb/migrations/0004_run_counts.sql` (new), `internal/state/scannerdb/runs.go`, `internal/state/scannerdb/db_test.go`
- `internal/scanner/pipeline.go`, `internal/scanner/pipeline_test.go`
- `internal/snapshot/snapshot.go`, `internal/snapshot/snapshot_test.go`
- `internal/servecmd/snapshot.go`, `internal/servecmd/scannerinfo.go`, plus a new or extended test there
- `internal/ui/dashboard.go`, `internal/ui/scannerpage.go`, `internal/ui/help.go`, `internal/ui/scanner_layout_test.go`, `internal/ui/testdata/*.golden`
- `docs/proposal.md`, `docs/site/command-center.md`, `docs/site/command-center/issue-and-job-pages.md`
