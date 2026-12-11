# Plan for #787

## Implementation

### Steps
1. In `internal/ui/hold_test.go`, `TestHoldLabelCall` (lines ~169-171): replace `n, _ := m.Update(cmd())` and `m = n.(Model)` with `m.Update(cmd())` discarding results (`_, _ = m.Update(cmd())`). The test only checks `calls`, which the command closure fills in; the reassigned `m` is never read (staticcheck SA4006). Behaviour is unchanged.

### Network inputs
None.

### Test plan
- Run `go test ./internal/ui -run TestHoldLabelCall`: expect pass, calls == one `{7, "ard:hold", true}` entry.
- Run `make lint test`: expect no SA4006 finding in internal/ui and all tests pass.

### Risk
Low. Test-only, no protected paths, no public interface.

### Size
S. Files: `internal/ui/hold_test.go` (about 2 lines).
