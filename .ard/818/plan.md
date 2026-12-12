# Plan for #818

## Implementation

### Steps
1. `internal/controller/lock_unix.go`, `AcquireLeader`: replace `defer f.Close()` (line 50, flock-failure branch) with `defer func() { _ = f.Close() }()`. The flock error is the one returned; a close error adds nothing.
2. Same function, lines 57-59: the holder metadata is advisory (`holder()` already tolerates an unreadable file), so a failed write must not fail acquisition. Change `fmt.Fprintf(f, ...)` to `_, _ = fmt.Fprintf(f, ...)` with a one-line comment saying the write is best effort and the flock is what matters. Behaviour is unchanged.
3. `internal/controller/lock_unix_test.go`: for `l.Release()` at lines 61, 103, 131 and `l2.Release()` at line 86, use `t.Cleanup`/`defer` closures that call `t.Errorf` on error where `t` is available (lines 61, 86, 131); at line 103 (check context first; it may be inside a goroutine/helper) use `_ = l.Release()` if `t` is not usable. Lines 125-126: `_ = cmd.Process.Kill()` and `_ = cmd.Wait()` (Wait returns a "signal: killed" error by design). Lines 24 and 28 (helper subprocess writing to stdout): `_, _ = os.Stdout.WriteString(...)`.
4. `internal/controller/status_test.go` line 331: `defer st.Close()` becomes `defer func() { _ = st.Close() }()` (or a `t.Errorf` on error).
5. Run `make lint test`; confirm no errcheck findings remain in `internal/controller`.

### Network inputs
None.

### Test plan
No new tests; behaviour is unchanged. Existing tests in `internal/controller` (`TestLeaderExcludesSecondAndReleases`, the other lock tests, the status tests) must still pass. Command: `make lint test` (or `go test ./internal/controller/...`). Failure case to check: a held lock still returns `ErrLeaderHeld` naming the holder.

### Risk
Low. No public interface changes and no protected paths. The lock is security-adjacent but only explicit discards are added; acquisition logic is untouched.

### Size
S. Files: `internal/controller/lock_unix.go`, `internal/controller/lock_unix_test.go`, `internal/controller/status_test.go`.
