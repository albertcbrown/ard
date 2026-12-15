# Plan for #1060

## Implementation

### Steps
Convention already used in the repo (for example internal/ui/transcript_test.go:22, internal/costs/costs_test.go:50, internal/controller/lock_unix_test.go:61): discard the error explicitly, `defer func() { _ = x.Close() }()` and `_ = x.Close()`. Use it everywhere below; no behaviour changes. Read each line before editing, since line numbers come from the scan.

1. `internal/servecmd/serve.go`: wrap the deferred calls as `defer func() { _ = x.Close() }()` for `lf.Close` (~211), `store.Close` (~247), `scanners.Close` (~249) and `d.Close` (~260, inside `if d.Close != nil`), and `leader.Release` (~183). Change the `logs:` line (~217) to `defer func() { _, _ = fmt.Fprintln(e.Stderr, "logs:", path) }()`. The output stays exactly the same. Reason: the errors are unactionable at shutdown, and the stderr line is best-effort.
2. `internal/servecmd/uilog.go`: `_ = f.Close()` at ~49 and ~54 (open error paths: the original error is the one returned), `_ = c.f.Close()` at ~69 (rotation; the rename error follows), `_ = r.Close()` at ~110 and `_ = pw.Close()` at ~116.
3. `internal/servecmd/scannerinfo.go` ~254 (moved after #1049): `defer func() { _ = f.Close() }()` (read-only file).
4. `internal/servecmd/rebuild_test.go`: ~88 `t.Cleanup(func() { _ = db.Close() })`; ~164 `defer func() { _ = leader.Release() }()`; ~194 `defer func() { _ = w.Scanners.Close() }()`.
5. `internal/servecmd/serve_test.go`: `st.Close` at ~228, ~282, ~661 and `l.Release()` at ~851, all as `_ =` (wrap in a func for defers).
6. `internal/servecmd/uilog_test.go`: ~24 `pr.Close`, ~25 `pw.Close`, ~54 `lf.Close`, wrapped the same way.
7. Run `golangci-lint run ./internal/servecmd/...` (via `make lint`) and confirm none of the 19 listed findings remain.

### Network inputs
None.

### Test plan
- No new tests: the change is mechanical. The existing tests in internal/servecmd (serve_test.go, uilog_test.go, rebuild_test.go) must keep passing, especially the test covering the `logs:` stderr line, which must be unchanged.
- Command: `make lint test` (or `go test ./internal/servecmd/...` while iterating).
- Failure case: if lint reports a new finding in a touched line, such as a `Fprintln` result that is only partly discarded, fix it in the same style.

### Risk
Low. Only the discarding of already-ignored errors changes. No public interface, migration or protected path is touched (all files are under internal/servecmd). Shutdown ordering of the defers is unchanged. Do not reorder them, because the comment about the `logs:` line depends on the order.

### Size
S (about 40 changed lines). Files: internal/servecmd/serve.go, uilog.go, scannerinfo.go, rebuild_test.go, serve_test.go, uilog_test.go.
