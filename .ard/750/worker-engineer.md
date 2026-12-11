---
role: engineer
status: done
attempt: 1
---
Reworks the Dashboard's Budget & limits box: one row per limit window with a live reset countdown, and spend for the session, last 24h, 7d and 30d beside the daily cap. A single new store query serves all rolling periods, so the once-a-second snapshot adds one indexed query.

## Changes
- `internal/state/usage.go`: `SpendPeriods` (one pass, all periods, per stage/role and repo, placeholders only) and `EarliestUsage`.
- `internal/snapshot/snapshot.go`: `StateSource` gains both methods; `SpendView` and `RoleSpend` gain `Last24h/Last7d/Last30d`, `SpendView` gains `Since30d` (set only when history is under 30 days). Filled in `Take`; a query error goes to `Errors` and leaves `Today` intact.
- `internal/ui/dashboard_limits.go` (new): `limitRows(m, g, w, h)` with S/M/L layouts by inner width and a height-driven drop order. It shows `n/a (API key)` or `no reading yet` when there are no windows, `reset` and a dim bar for a stale reading, `-` for unknown values, `+` for unpriced steps, and `resumes in ...` for paused work. A dropped paused detail becomes `N paused` in the box title (`dashboard.go`).
- `internal/ui/dashboard_test.go`: fixtures use real status `allowed`, get period spend, and the golden test adds 200x60. All affected goldens are regenerated.
- `docs/proposal.md`: view 1 paragraph describes the new box.

## Testing
- `go test ./internal/state ./internal/snapshot ./internal/ui ./internal/servecmd ./internal/budget`: all pass. `go vet ./...` is clean. `make lint test` timed out at the 2-minute tool limit, so I ran these directly.
- Added `TestSpendPeriods` (boundaries, unpriced, same role under two stages, empty), `TestEarliestUsage`, `TestSpendRolling`, and `dashboard_limits_test.go` (fit at widths 26/41/52 x heights 6/10/16/23 over 7 fixtures, content cases, countdown ticking).
- `golangci-lint` on the touched packages reports nothing for my files; other findings are in files I did not touch.

## Open issues
- Kimi-only setups: the snapshot does not say which agents are kimi, so `n/a (API key)` is shown for the API-key credential only (`AuthMode` apikey or an `*API_KEY*` credential name).
- Limit bars are coloured by `Status` and `Blocks` only; the stop-workers thresholds are not numbers in the snapshot.
- `Today` stays on the UTC day, and the Jobs box session total is left for #751.
- The status word is shown only in the L band; the 7d/30d columns of L are never dropped.
