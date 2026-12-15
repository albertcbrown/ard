# Plan for #1103

## Implementation

### Steps
1. `internal/committer/committer_test.go` line 196 (inside the table loop in the test using `racer`): replace
   `if !errors.Is(err, tc.wantErr) && !(tc.wantErr == effects.ErrStaleLease && errors.Is(err, effects.ErrNonFastForward)) {`
   with
   `if !errors.Is(err, tc.wantErr) && (tc.wantErr != effects.ErrStaleLease || !errors.Is(err, effects.ErrNonFastForward)) {`
   This is the De Morgan form (`!(A && B)` = `!A || !B`) and removes the QF1001 finding. The logic is unchanged. Do not touch any other line.
2. Run `make lint test`, or at least `go test ./internal/committer/` and `make lint`, and confirm the QF1001 finding for this file is gone.

### Network inputs
None.

### Test plan
- No new tests. The existing table-driven test in `internal/committer/committer_test.go` covers the condition: the stale-lease case that accepts `effects.ErrNonFastForward` and the cases that fail on a mismatched error.
- Command: `go test ./internal/committer/` then `make lint test`.
- Edge: a wantErr of ErrStaleLease with a non-fast-forward error must still pass, and any other mismatch must still fail.

### Risk
Low. It is a test-only boolean rewrite with identical semantics. No protected paths, public interfaces, migrations or concurrency are touched.

### Size
S (about 1 changed line). Files touched: `internal/committer/committer_test.go`.
