# Plan for #1046

## Implementation

### Steps
1. `internal/reviewfix/harness_test.go`, line 101 in `newHarnessAt`: replace `t.Cleanup(func() { st.Close() })` with `t.Cleanup(func() { if err := st.Close(); err != nil { t.Errorf("close store: %v", err) } })`. This satisfies errcheck and reports real close failures.
2. Same file, line 109: replace `t.Cleanup(func() { d.Close() })` with the same pattern, using `d.Close()` and the message `close dry-run effects`. Check that the `effects.NewDryRun` return type's `Close` returns `error` (errcheck reports it, so it does).
3. Run `make lint test`.

### Network inputs
None.

### Test plan
- No new tests. This is a test-helper change only.
- Run `go test ./internal/reviewfix/...` and `make lint test`. The two errcheck findings should be gone.
- Failure case: if the dry-run `Close` returns an error on a normal path (for example, because it flushes a ledger that the test never wrote), the existing tests will now fail. In that case, make the cleanup tolerate that specific error and say why in a comment.

### Risk
Low. It only touches a test file. No protected paths, public interfaces, migrations or security-sensitive code.

### Size
S. One file, `internal/reviewfix/harness_test.go`, about 6 changed lines.
