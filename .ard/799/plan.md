# Plan for #799

## Implementation

### Steps
1. Edit `internal/servecmd/controls_test.go` (existing; test-only, no production change). Add table-driven `TestCfgMax`: `&controls{w: &wiring{}}` returns `config.DefaultMaxPods` with no cfg loaded; after `w.cfg.Store(&config.Resolved{MaxPods: 5})` it returns 5. Add the `config` import.
2. In the same file add `TestSlotUpDown`: build `w := &wiring{}`, `w.cfg.Store(&config.Resolved{MaxPods: 3})`, `w.pool.Store(pool.New(pool.Options{Max: 3}))`, `c := &controls{w: w}`.
   - `SlotUp()` returns `"max_pods 4 (config 3)"`, and `w.pool.Load().Stats()` shows the new max if Stats exposes it.
   - `SlotDown()` returns `"max_pods 3 (config 3)"`.
   - Step down repeatedly to 1, then once more: message `"max_pods 1: at limit (1..6)"`.
   - Step up to `slotLimit(3)` (6), then once more: at-limit message.
   - With the pool not stored, `SlotUp()` and `SlotDown()` return `"pool not ready"` and a nil error.
3. Optional: a draining case for SlotDown, where a held slot makes `Stats().Held > n`. Acquire slots via the pool API as other servecmd tests do (see `limits_test.go`). Skip it if the setup is heavy.
4. Run `go test ./internal/servecmd -run 'CfgMax|SlotUpDown|SlotKey'`, then `make lint test`.

### Network inputs
None.

### Test plan
- `TestCfgMax` (`controls_test.go`): no config gives `DefaultMaxPods` (3); config with MaxPods 5 gives 5.
- `TestSlotUpDown` (`controls_test.go`): the cases listed in step 2, including the at-limit edges and the pool-not-ready path.
- Command: `make lint test`.
- Edge cases: lower bound 1 and upper bound `min(2*cfg, 16)`. No failure paths return an error.

### Risk
Low. Test-only, one file, no protected paths, no public interface changes.

### Size
S. Files: `internal/servecmd/controls_test.go`.
