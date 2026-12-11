# Plan for #750

## Implementation

### Steps

1. `internal/state/usage.go` (new `SpendPeriods`, new `Earliest`): add
   `type PeriodBounds struct{ Name string; From time.Time }` and
   `func (s *Store) SpendPeriods(ctx, bounds []PeriodBounds) (map[RoleKey][]Spend, []Spend, error)`.
   One query over `step_usage u JOIN jobs j` with `WHERE u.recorded_at >= min(From)`, `GROUP BY j.stage, j.role`, and per period
   `COALESCE(SUM(CASE WHEN u.recorded_at >= ? THEN u.cost_usd END),0)` and `COALESCE(SUM(u.recorded_at >= ? AND u.cost_usd IS NULL),0)`.
   Build the SQL from the bounds list (placeholders only, no string-formatted values). The repo total is the sum of the roles, as in `spendBetween`.
   Also add `func (s *Store) EarliestUsage(ctx) (time.Time, bool, error)` = `SELECT MIN(recorded_at) FROM step_usage` (uses the `step_usage_recorded` index), for the "30d*" span note. Reason: one pass per `Take`, serves #751 too.
2. `internal/snapshot/snapshot.go`: extend the `StateSource` interface with `SpendPeriods` and `EarliestUsage`. Add `PeriodLast24h/7d/30d` constants ("24h","7d","30d"). Add `Last24h, Last7d, Last30d SpendPeriod` and `Since30d time.Time` (earliest record, zero when the data covers 30 days or more, or there is none) to `SpendView` and `RoleSpend`. Fill them in `Take` (after the existing `SpendSince`) from one `SpendPeriods` call with bounds `now-24h, now-7d, now-30d` (from `snap.TakenAt`), plus `EarliestUsage`. Keep `Today` on the UTC `DayFrom` boundary (#749 / `internal/timefmt` is not on main; use its helper in a follow-up). Session stays zero when `SessionStart` is unknown. Failures go through `fail(...)`. Extend `addSession`/`spendView` helpers with a small `addPeriods`.
3. `internal/snapshot/config.go` and `LimitsView`: confirm `Config.AuthMode/AuthInUse` is already available (no change). Add the stop-workers threshold numbers only if cheap; otherwise colour by `Status` and `Blocks` only (the owner's decision 4 asks for status colouring).
4. Fix every fake `StateSource` implementation so the build passes: `internal/snapshot/snapshot_test.go`, `internal/snapshot/eta_test.go`, `internal/servecmd/scannerinfo_test.go` (grep for `SpendSince(` in test fakes), and any `internal/servecmd` wiring (`*state.Store` already satisfies the interface).
5. `internal/ui/dashboard.go`: rewrite `limitRows(m, g, w, short)` as `limitRows(m, g, w, h)`; pick the band by inner width (S <34, M 34-47, L >=48), build rows per the issue's layouts, then apply the drop order by height. Update the call in `renderDashboard` (`dashboard.go:566`) to pass `ph-2`; compute a title right-side `N paused` when the paused detail is dropped. Never silently cut paused work.
   - Label map: `five_hour`->`5-hour`/`5h`, `seven_day`->`weekly`/`wk`, `seven_day_opus`->`w. opus`/`opus`, `seven_day_sonnet`->`w. sonnet`/`son`; others raw via `Trunc`. Order: 5-hour, weekly, then model windows when room, else a dim `+N windows`.
   - Countdown: `remaining(x.ResetsAt.Sub(m.clock()))` from `internal/ui/eta.go` (the shared formatter from #738, already on main); `-` when `ResetsAt` is zero; dim bar and `reset` when `ResetsAt` is not after `m.clock()`.
   - API key / kimi: `n/a (API key)` when there are no windows and `Config.AuthInUse`/`AuthMode` says apikey (or every agent role is kimi if the snapshot exposes that; otherwise apikey only, noted below); otherwise `no reading yet` for OAuth.
   - Money: session, 24h, 7d, 30d from `SpendPeriod` (`-` when `!Any`, `+` suffix when `Unpriced > 0`, dim `N steps unpriced (not in totals)` when room), `30d*` with `since Jan 2` (UTC) when `Since30d` is set; `today` bar with `$x / $cap` and the cap bar yellow at 80%, red when `CappedNow` is non-empty. Limit bars: yellow on `allowed_warning`, red on `rejected` or a block (`s.Limits.Blocks`); use `yellowStyle`, `redStyle`, `dimStyle`. Paused: `resumes in <remaining>` using `m.clock()`.
   - Every row must be clipped to the inner width (use existing `Trunc`/width helpers; wide runes are not expected).
6. `internal/ui/jobs` box (`dashboard.go` `jobsRows`, `sessCost` title): leave as is; #751 owns the per-role split and removes the session total. Note the owner wants no number in both boxes; the Jobs title change belongs to #751 and is not done here (see Open issues).
7. `internal/ui/dashboard_test.go`: change fixture statuses to `allowed`; add `{200, 60}` to `TestDashboardGolden`; regenerate goldens with the repo's `-update` flag (`dashboard-{idle,busy}-{80x24,120x40,160x45,200x60}`, `dashboard-focus-limits-*`).
8. `docs/proposal.md` (~lines 564-566): update the view 1 paragraph: periods shown, session = since `ard serve` started, 24h/7d/30d rolling vs. `today`/cap on the UTC day, `n/a (API key)` rule, partial-30d note.

### Network inputs
None.

### Test plan
Command: `make lint test` (targeted: `go test ./internal/state ./internal/snapshot ./internal/ui ./internal/servecmd`).
- `internal/state/usage_test.go` `TestSpendPeriods` (table): steps at exactly `now-24h` (in 24h), 1s earlier (out of 24h, in 7d), at `now-30d` (in), 1s earlier (out of all), null cost (counted in `Unpriced`, not USD), same role name under two stages (separate keys), empty DB (zero spends). `TestEarliestUsage`: empty -> false; two rows -> the minimum.
- `internal/snapshot/snapshot_test.go`: fake `StateSource` fills 24h/7d/30d and per role; `Since30d` set only when the earliest record is under 30 days old; session is zero when `SessionStart` is unknown; a query error lands in `Errors` and leaves `Today` intact.
- `internal/ui/dashboard_limits_test.go` (new): table by inner width 26/41/52 and height 6/10/16/23 with fixtures: OAuth two windows; four windows (`+N windows` fallback); API key (`n/a (API key)`); kimi only; OAuth no reading; reset in the past (`reset`, dim, never negative); zero `ResetsAt` (`-`); no spend (`-`); unpriced (`+`, note); partial 30d (`30d*`); repo capped (red); two paused items (title count when no row). Assert every line's display width <= box width.
- Clock: a fixed `Model.now`; two renders one second apart differ by one second in the countdown.
- Golden tests as in step 7. Edge: ASCII glyph mode keeps `g.bfill`/`g.bempty`.

### Risk
Medium. Adds methods to the `snapshot.StateSource` interface (all fakes must be updated); `Take` runs once a second, so the single query must stay on the `recorded_at` index; heavy golden churn. No protected paths (`.github/`, `.ard/*`) are touched, no migration, no concurrency changes. docs/proposal.md is the design source of truth, so the wording matters.

### Size
L (roughly 900-1,300 changed lines including goldens). Files: `internal/state/usage.go`, `internal/state/usage_test.go`, `internal/snapshot/snapshot.go`, `internal/snapshot/snapshot_test.go`, `internal/snapshot/eta_test.go`, `internal/servecmd/scannerinfo_test.go`, `internal/ui/dashboard.go`, `internal/ui/dashboard_test.go`, new `internal/ui/dashboard_limits_test.go`, `internal/ui/testdata/dashboard-*.golden`, `docs/proposal.md`.
