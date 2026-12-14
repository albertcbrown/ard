# Plan for #1006

## Implementation

### Steps
1. `internal/jobpost/post.go`, `readKey` (line 63): replace `defer f.Close()` with `defer func() { _ = f.Close() }()`. The file is read-only, so a close error carries no information and the result is ignored on purpose.
2. `internal/jobpost/post.go`, `serve` (line 96): change `srv.Close()` to `_ = srv.Close()`. This is the fallback after a failed Shutdown, and the function returns nil by design.
3. `internal/jobpost/post_test.go`, add a new helper `mustWrite(t *testing.T, name string, data []byte, perm os.FileMode)` that calls `t.Helper()`, `os.WriteFile`, and `t.Fatal` on error. Use it for every `os.WriteFile` finding (lines 68-72, 146, 182, 187). Check `os.MkdirAll` in `start` (35, 36) with `t.Fatal`. Check `os.Chmod` (101, 102, 111, 115) with `t.Fatal`. The deferred restore at 102 becomes `defer func() { _ = os.Chmod(r.work, 0o755) }()` or `t.Cleanup` with a check. Check `os.Remove` (186) with `t.Fatal`.
4. `post_test.go`: for `resp.Body.Close` (61), `first.Body.Close` (153) and `busy.Close` (190), use `defer func() { _ = x.Close() }()`. Also check the `net.Listen` error on line 189 (`busy, _ :=`) with `t.Fatal`, since it is next to the finding.
5. Run `make lint test`. Behaviour and interfaces are unchanged.

### Network inputs
None.

### Test plan
- Existing tests in `internal/jobpost/post_test.go` (`TestPost` subtests, `TestRunKeyAndPort`) must still pass unchanged in behaviour. Command: `go test ./internal/jobpost/` then `make lint test`.
- Edge: the chmod 0o000 subtests must still restore permissions, so `t.TempDir` cleanup works.
- Failure case: none needed beyond a clean lint run. Confirm `golangci-lint` reports no errcheck findings in `internal/jobpost`.

### Risk
Low. Two lines of production code change, with no behaviour change. No protected paths, public interfaces, migrations or concurrency changes.

### Size
S. Files: `internal/jobpost/post.go`, `internal/jobpost/post_test.go`.
