# Plan for #1073

## Implementation

### Steps
1. In `internal/merger/loop_test.go` (about line 156, the table loop in the not-merged test), replace `h.tick() //nolint:errcheck // the first tick only records the head` with `_, _ = h.tick() // the first tick only records the head; wantErr cases may fail here (FailNext is queued twice), only the second tick's error is asserted`. Reason: the first tick can legitimately return an error in the `wantErr` cases, so asserting nil would be wrong; an explicit blank discard satisfies errcheck and removes the directive.
2. Run `make lint test` and confirm the nolint finding no longer appears. No other file changes.

### Network inputs
None.

### Test plan
- Existing table test in `internal/merger/loop_test.go` (all cases, including the wantErr ones) must still pass unchanged: `go test ./internal/merger/...`, then `make lint test`.
- Edge: "required checks unreadable" and "rules forbidden by permission" cases may error on the first tick; the discard keeps them passing.
- No new tests; this is a lint-only edit.

### Risk
Low. Test-only, one line, no protected paths, public interfaces or concurrency touched.

### Size
S. Files: `internal/merger/loop_test.go`.
