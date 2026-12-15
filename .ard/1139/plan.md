# Plan for #1139

## Implementation

### Steps
1. `internal/closeout/cause_test.go` line 31, in `TestCauseFailedWithTail`: replace `b.WriteString(fmt.Sprintf("step %02d\n", i))` with `fmt.Fprintf(&b, "step %02d\n", i)` (fixes staticcheck QF1012; same output). The `fmt` import stays in use.

### Network inputs
None.

### Test plan
- `go test ./internal/closeout/ -run TestCauseFailedWithTail` passes unchanged (file: internal/closeout/cause_test.go).
- `make lint test` reports no QF1012 for internal/closeout.
- Edge/failure cases: none; log content is identical.

### Risk
Low. Test-only change, no public interface, not a protected path. Issue 1145 (ST1018, same package) may touch nearby lines, so a merge conflict is possible.

### Size
S. Files: internal/closeout/cause_test.go (1 line).
