# Plan for #1135

## Implementation

### Steps
1. `internal/merger/loop_test.go` line 516, in `(*claimStore).RunningJobs`: change `c.Store.CreateJob(ctx, ...)` to `c.CreateJob(ctx, ...)`. `claimStore` embeds `*state.Store` and does not override `CreateJob`, so the promoted method is the same call. Leave line 513 (`c.Store.RunningJobs`) alone: `claimStore` overrides `RunningJobs`, so dropping `Store` there would recurse.
2. Run `make lint test` and confirm the QF1008 finding at that line is gone.

### Network inputs
None.

### Test plan
- Existing tests in `internal/merger` (`go test ./internal/merger/...`) must pass, including the test that uses `claimStore`.
- `make lint test` reports no QF1008 in `internal/merger/loop_test.go`.
- Edge case: the `c.Store.RunningJobs` selector at line 513 must stay.

### Risk
Low. This is a test-only, behaviour-preserving change. It touches no protected path, public interface, migration or security-sensitive code.

### Size
S (1 changed line). Files: `internal/merger/loop_test.go`.
