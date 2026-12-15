# Plan for #1154

## Implementation

### Steps
1. `internal/budget/override_test.go`: add `TestCeiling` (table-driven): `Ceiling(50)==100`, `Ceiling(0)==0`, `Ceiling(4)==8`, `Ceiling(12.5)==25`. Also assert `Floor(cfg) <= Ceiling(cfg)` for those inputs. Reason: the scanner needs a test that names `Ceiling` (`override.go:36`).
2. `internal/budget/override_test.go`: add `TestOverrideSetLog`. Build `o := NewOverride(nil)` and call `o.SetLog(slog.New(slog.NewTextHandler(&buf, nil)))` with a `bytes.Buffer`. Then call `o.Step(10, 50, now)` and check that the buffer contains `budget.override`, `reason=key`, `from=50` and `to=60`. Add a second case: `NewOverride(logger)` followed by `SetLog(nil)` and `Step` must not panic and must write nothing. Imports needed: `bytes` and `log/slog`.
3. `internal/budget/tokens_test.go`: add `TestTokenCapBlocked` (table-driven over `TokenCap{Used, Cap, Worst}`). Cases:
   - used 0, cap 100, worst 0: false.
   - used 50, cap 100, worst 40: false.
   - used 50, cap 100, worst 60: true (remaining 50 < 60).
   - used 100, cap 100: true.
   - used 150, cap 100: true.
   - used 0, cap 100, worst 500: false (min(worst, cap)=100, remaining 100 is not < 100).
   - used 10, cap 100, worst 500: true (remaining 90 < 100).
   
   Each case calls `c.Blocked()` by name. The existing `tokenBlocked` rule is in `tokens.go:21`.
4. Run `go test ./internal/budget/` and then `make lint test`.

### Network inputs
None.

### Test plan
- `TestCeiling` in override_test.go: inputs 50, 0, 4 and 12.5 give 100, 0, 8 and 25.
- `TestOverrideSetLog` in override_test.go: a logger set after construction receives the `budget.override` event. `SetLog(nil)` is silent and does not panic.
- `TestTokenCapBlocked` in tokens_test.go: the table above. It covers the boundaries used == cap, remaining == worst and worst > cap.
- Command: `go test ./internal/budget/` (the full run is `make lint test`). No network. No production code changes.
- Failure case: a nil logger must not panic (`logf` guards it).

### Risk
Low. Only `_test.go` files change. No protected paths, public interfaces, migrations or concurrency are touched. (`SetLog` takes a mutex, but the test is single-goroutine.)

### Size
S (about 60 changed lines). Files: `internal/budget/override_test.go`, `internal/budget/tokens_test.go`.
