# Plan for #1045

## Implementation

### Steps
1. `internal/reviewer/aid.go` (~line 141): replace `defer rc.Close()` with `defer func() { _ = rc.Close() }()` plus a one-line comment: the aid output is a read-only log stream already fully read (or abandoned on failure), so a close error carries no information and the result is already decided. Satisfies errcheck without changing behaviour.
2. `internal/reviewer/harness_test.go` (~line 268): change `t.Cleanup(func() { st.Close() })` to check the error: `t.Cleanup(func() { if err := st.Close(); err != nil { t.Errorf("close store: %v", err) } })`.
3. `internal/reviewer/harness_test.go` (~line 276): same for the dry-run effects `d`: `if err := d.Close(); err != nil { t.Errorf("close dry-run effects: %v", err) }`.
4. Run `make lint test`. If `d.Close` or `st.Close` fails in an existing test because of double close or similar, use `t.Logf` instead of `t.Errorf` and note it in the PR.

### Network inputs
None.

### Test plan
- No new tests; this is lint cleanup with no behaviour change.
- Run `go test ./internal/reviewer/...` and `make lint test`; expect no errcheck findings under internal/reviewer and all tests passing.
- Failure case: a Close error in a test cleanup now reports a test failure (`t.Errorf`).

### Risk
Low. Test cleanups and one deferred close on a read stream. No protected paths, public interfaces, migrations or security-sensitive logic.

### Size
S. Files: `internal/reviewer/aid.go`, `internal/reviewer/harness_test.go`.
