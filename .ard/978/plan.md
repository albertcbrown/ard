# Plan for #978

## Implementation

### Steps
1. `internal/jobexec/exec.go` `run` (lines 61, 66): replace `defer outFile.Close()` and `defer devNull.Close()` with `defer func() { _ = outFile.Close() }()` and the same for devNull. Reason: outFile is fsynced in `finish` before the done marker, and devNull is read-only, so a close error cannot change the result. Add a short comment saying so.
2. `exec.go` line 81: `_, _ = fmt.Fprintf(stderr, "job-exec: %v\n", err)`. The stderr write is best effort and the real error is already returned through the exit code.
3. `exec.go` `finish` (lines 163, 167): the error paths already return the earlier error, so use `_ = f.Close()` there. The final `return f.Close()` stays as is.
4. `exec.go` `groupReadable` (line 177): `_ = filepath.WalkDir(...)`. Inside the callback use `_ = os.Chmod(...)` on both branches (lines 187, 189). The walk is deliberately best effort and keeps its existing no-return-value signature, so no job fails where it used to succeed. Extend the doc comment to say errors are ignored on purpose.
5. `internal/jobexec/exec_test.go` `fakeAgent`: fail loudly in the helper child process. On error from `c.Start`, `os.WriteFile`, `os.Mkdir` (lines 47-52), print to stderr and `os.Exit(3)`. For `fmt.Fprintln` (lines 36-37) use `_, _ =`, since stdout and stderr writes in the fake are only the output under test.
6. `exec_test.go` `setup` (line 70): `if err := os.MkdirAll(d, 0o755); err != nil { t.Fatal(err) }`.
7. `exec_test.go` line 199: `_ = syscall.Kill(pid, syscall.SIGKILL)` (cleanup of a possibly gone process, followed by `t.Error`).
8. `exec_test.go` line 206 (`TestExecPlantedDoneAndPerms`): `if err := os.WriteFile(...); err != nil { t.Fatal(err) }`.
9. Run `golangci-lint run ./internal/jobexec/...` (via `make lint`) and confirm no errcheck findings remain. Check that the lint config does not already exclude `_ =` forms.

### Network inputs
None.

### Test plan
- No new behaviour. Existing tests in `internal/jobexec/exec_test.go` (exit codes, sleep, ignoreterm, grandchild, planted done marker and perms) must pass unchanged: `make lint test`, or `go test ./internal/jobexec/...`.
- Failure case: the fake agent and `setup` now fail on setup errors. Check by reading, not by a new test.
- Edge case: `perm` mode still produces the g+r bits that `TestExecPlantedDoneAndPerms` asserts, which shows the best-effort chmod walk is unchanged.

### Risk
Low. Behaviour in exec.go is unchanged: errors are discarded explicitly where they were already ignored. Not in the protected paths in `merge.protected_paths`. No public interface, migration or concurrency change. The code is security-adjacent (noFollow, symlink handling), but those lines are not touched.

### Size
S. Files: `internal/jobexec/exec.go`, `internal/jobexec/exec_test.go`.
