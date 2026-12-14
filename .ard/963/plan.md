# Plan for #963

## Implementation

### Steps

Decisions for review: ceiling is 2× the configured cap (like `slotLimit`), floor is min($10, today's spend rounded down to $10); the override also clears at local midnight in the display zone.

1. `internal/budget/override.go` (new): `type Override struct{ mu sync.Mutex; log *slog.Logger; now func() time.Time; usd, base float64; day time.Time }` modelled on `slotOverride` (internal/servecmd/slots.go). Methods: `Effective(cfgCap float64) float64` (clears and logs `budget.override ... reason=config_changed` when `base != cfgCap`, and `reason=midnight` when `zoneDayStart(now)` differs from `day`), `Active(cfgCap) (float64, bool)`, `Step(delta, cfgCap, spentToday float64) (to float64, changed bool)`, plus `Floor(cfgCap, spent)` and `Ceiling(cfgCap)=2*cfgCap`. Each change logs `budget.override from= to= cfg= reason=key`. In memory only; config is never written.
2. `internal/budget/budget.go`: add `Gate.SetOverride(*Override)`. In `Denied` and `Capped`, replace `cfg.BudgetUSDPerDay` with the effective cap (`g.repoCap(cfg)`). Add `Gate.EffectiveRepoCap() (cap float64, cfgCap float64, override bool)` and `Gate.SpentToday(ctx)`. The budget notice (`notice.go`) uses `Capped`, so it follows the same cap; add no new GitHub writes.
3. `internal/servecmd/budget.go`: own one `budget.Override` on `wiring` (new field next to `slots` in serve.go ~539), wired in `budgetGate()` with `w.Log` and `w.budgetNow`.
4. `internal/servecmd/controls.go`: add `BudgetUp() (string, error)` and `BudgetDown() (string, error)` calling a shared `budgetStep(±10)`. It reads cfg and today's spend, calls `Override.Step`, and returns a toast: `daily cap $60 (config $50)` or `daily cap $50: at limit ($10..$100)` with no change. On a change, call `c.w.wakeLoops("budget", c.loops...)` so waiting loops run without a poll. It never touches running jobs.
5. `internal/snapshot/snapshot.go` (`spendView`, ~798): `RepoCap` becomes the effective cap; add `SpendView.RepoCapConfig float64` and `RepoCapOverride bool`, filled from a new `Tools.BudgetCap` hook set in `internal/servecmd/snapshot.go` (next to `Override`). `internal/snapshot/config.go` (near the `MaxPods` fields ~140): no budget row exists there today, so add new `BudgetCap`, `BudgetCapConfig` and `BudgetOverride` fields filled from `snap.Spend`.
6. `internal/keymap/keymap.go` (after the `run_now` line ~85): `sc(ScreenDashboard, "budget_up", "raise today's spend cap by $10", "]")` and `sc(ScreenDashboard, "budget_down", "lower today's spend cap by $10", "[")`. Check `keymap_test.go` for a list of actions and conflicts, and for `docs/site/configuration.md` action list (see conflict note in Open issues).
7. `internal/ui/model.go`: extend `Controls` with `BudgetUp()` and `BudgetDown()` (update test fakes). `internal/ui/keys.go` (near `run_now` handling ~281): when `act` is `budget_up` or `budget_down` and `m.view == 1 && m.focus == boxLimits`, call `m.slotKey`-style helper `m.budgetKey(f)`; otherwise show toast "focus Budget & limits first".
8. `internal/ui/dashboard.go` (~569): box hint `m.expandRow(keymap.ScreenDashboard, "{budget_down}/{budget_up} cap")` instead of the empty hint where there is room. `internal/ui/dashboard_limits.go` (~313): show `spend $52.10 / $60 (override, config $50)` when overridden; colour follows the effective cap. `internal/ui/config.go`: add a new `budget_usd_per_day` row (none exists today) showing the effective cap and marking an override, next to the max-pods row. `internal/ui/help.go`: add `{budget_up}`/`{budget_down}` to the dashboard help section (~244 region).
9. `docs/proposal.md`: budget section (~462–488 and the `budget_usd_per_day` config line) gets runtime override, bounds, reset rules; the command center dashboard bullet gets the keys. No new labels.
10. Tests (below); update goldens with the repo's golden update flag (see `internal/ui` tests).

### Network inputs
None.

### Test plan
Command: `make lint test`.
- `internal/budget/override_test.go`: raise ($50→$60); lower; ceiling (at $100 raise is a no-op, changed=false); floor (cap $10 stays; spend $37 gives floor $30); clear on config change (base differs, event `config_changed`); clear at midnight (fake `now` crosses display-zone midnight, incl. a non-UTC zone); `Step` logs one `budget.override` per change and none at a bound.
- `internal/budget/budget_test.go`: `Denied` allows a claim after a raise above spend; a lowered cap below spend denies; `Capped` uses the effective cap.
- `internal/servecmd/controls_test.go`: `BudgetUp/Down` toasts, wake called once per change and not at a bound, dry-run still changes the in-memory gate with no effects recorded.
- `internal/keymap/keymap_test.go`: both actions registered and remappable; conflict check passes.
- `internal/ui/keys_test.go`: `]`/`[` act only with `boxLimits` focused; elsewhere a toast and no control call.
- `internal/ui` goldens: Budget & limits box with override at 80x24, 120x40 and 200x60; config screen with override; help screen.
- Edge: no config loaded (cfg nil) gives a no-op toast; spend read failure gives a no-change toast.

### Risk
Medium. It changes the claim gate that enforces spend (security/cost-sensitive), adds public interfaces (`ui.Controls`, keymap actions) and touches concurrency (the override is shared by the UI goroutine and the pool; guard with a mutex). It touches no protected paths and no `.ard/config.yaml`. Open issue 958 also edits `docs/proposal.md` and `internal/budget/tokens.go`, so expect merge conflicts in the docs.

### Size
L (about 600–900 changed lines including goldens). Files: internal/budget/override.go (new), override_test.go (new), budget.go, budget_test.go; internal/servecmd/budget.go, controls.go, controls_test.go, serve.go, snapshot.go; internal/snapshot/snapshot.go, config.go; internal/keymap/keymap.go, keymap_test.go; internal/ui/model.go, keys.go, dashboard.go, dashboard_limits.go, config.go, help.go, tests and goldens; docs/proposal.md.
