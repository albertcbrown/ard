# Plan for #1133

## Implementation

### Steps
1. `internal/servecmd/serve_test.go`, `TestServeSecondInstanceExits` (lines ~122-131): replace the `for { if f.Pinned(1) { break } ... }` polling loop with `for !f.Pinned(1) { if time.Now().After(deadline) { t.Fatal("first serve never finished startup") }; time.Sleep(10 * time.Millisecond) }`. This lifts the break into the loop condition, which is what staticcheck QF1006 asks for. Keep the comment and `deadline` as they are. The behaviour doesn't change.
2. Run `make lint test`. Confirm QF1006 is no longer reported for this file.

### Network inputs
None.

### Test plan
- Existing test `TestServeSecondInstanceExits` in `internal/servecmd/serve_test.go` covers the change. Expected: it passes as before.
- Command: `go test ./internal/servecmd/ -run TestServeSecondInstanceExits -count=1`, then `make lint test`.
- Failure case: if the first instance never pins the status issue, the deadline still triggers `t.Fatal`.

### Risk
Low. Test-only change, no public interface or protected path. Issue #1138 (QF1008, same package) may touch the same file, so a merge conflict is possible, but the edited regions are likely different.

### Size
S. One file touched: `internal/servecmd/serve_test.go` (about 4 changed lines).
