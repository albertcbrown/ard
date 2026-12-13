# Plan for #916

## Implementation

### Steps
1. `internal/executor/local/docker.go`, `dockerHash`-style function at ~line 49 (the one writing to hash `h`): `hash.Hash.Write` never errors, so write `_, _ = fmt.Fprintf(h, ...)` and `_, _ = h.Write(b)` with a one-line comment saying so.
2. `docker.go` ~lines 132-133 and 155-156 (build and pull log append): keep best-effort behaviour, since the log is diagnostic and the docker error is returned anyway. Write `_, _ = f.Write(out)` and `_ = f.Close()` with a comment that the log is best-effort.
3. `docker.go` `dockerKill` (~line 167): write `_, _ = l.docker(ctx, "kill", "--signal", sig, h.Container)` with a comment that a kill is best-effort (the container may already be gone). Do not turn it into a failure.
4. `local.go` ~line 239 (`defer f.Close()` on a read-only log file in the tail-lines path): use `defer func() { _ = f.Close() }()`; read-only close errors carry no data loss.
5. Tests, `agentimage_test.go`, `configdir_test.go`, `hostwarn_test.go`, `local_test.go`, `misc_test.go`: use the finding lines in the issue.
   - `f.l.Cleanup(...)` and `second.Cleanup(...)` in defers and `t.Cleanup` closures: `_ = ...` (or log with `t.Logf` if the closure has `t`). Cleanup is teardown and must not fail the test.
   - Test setup calls (`os.WriteFile`, `os.MkdirAll`, `os.Mkdir`, `os.Symlink`, `os.Chtimes`): check and `t.Fatal(err)`. Where inside a subtest or closure, use that `t`. The fixture function at `local_test.go:58` takes a `testing.TB` or `t`; check which one it has.
   - Teardown calls (`os.RemoveAll(h.Home)`, `os.Remove(p)` in `configdir_test.go`, `r.Close()` at `local_test.go:144`, `defer f.Close()` in `misc_test.go:33`): `_ =` form. In `misc_test.go` also check the `os.Open` error with `t.Fatal` instead of `f, _ :=`.
   - Re-run `make lint` for the package, because the line numbers in the issue may have moved and new findings may appear.

### Network inputs
None.

### Test plan
- No new test cases; the change is behaviour-preserving. Run `go test ./internal/executor/local/...` and `make lint test`.
- Proof: `golangci-lint run ./internal/executor/local/...` reports no errcheck findings.
- Failure case: a setup call now fails its test on error (for example a read-only temp dir) rather than silently continuing.
- Docker integration tests (build tag) are not run.

### Risk
Low. The production edits only make already-ignored errors explicit and keep best-effort behaviour; no protected paths, interfaces, migrations or concurrency changes. The test edits can only make tests fail if setup truly fails.

### Size
M. Files: internal/executor/local/docker.go, local.go, agentimage_test.go, configdir_test.go, hostwarn_test.go, local_test.go, misc_test.go (about 60 changed lines).
