# Plan for #1106

## Implementation

### Steps
1. In `internal/servecmd/reaping_test.go` line 32 (`TestStartupHookOrder`), replace `!(resume < adopt && adopt < status)` with `resume >= adopt || adopt >= status`, so the line reads `if resume < 0 || adopt < 0 || status < 0 || resume >= adopt || adopt >= status {`. This is De Morgan's law applied to the negated conjunction, so behaviour is identical and QF1001 stops firing. Leave the `t.Errorf` message unchanged.

### Network inputs
None.

### Test plan
- Existing `TestStartupHookOrder` in `internal/servecmd/reaping_test.go` must still pass. Run `go test ./internal/servecmd -run TestStartupHookOrder`, then `make lint test`.
- Edge case: equal indices cannot occur for distinct names, and `>=` covers them anyway, matching the original `!(<)`.
- Failure case: the check should still report when the hooks are out of order. No new test is needed.

### Risk
Low. This is a test-only change with no protected paths, public interfaces, migrations, security code or concurrency.

### Size
S (about 1 changed line). Files touched: `internal/servecmd/reaping_test.go`.
