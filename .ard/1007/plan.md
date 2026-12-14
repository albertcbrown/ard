# Plan for #1007

## Implementation

### Steps
1. `internal/jobpre/pre.go`, `readSecret` (line ~82): replace `defer f.Close()` with `defer func() { _ = f.Close() }()`. The file is read-only, so a close error carries no data-loss risk.
2. `internal/jobpre/pre.go`, `run` (line ~118): handle `os.Setenv(k, v)`: `if err := os.Setenv(k, v); err != nil { return fmt.Errorf("set %s: %w", k, err) }`. This is an infrastructure failure, so return it as a plain error, not `perm(...)`; keep the exit-code semantics of the neighbouring `os.MkdirAll` error return.
3. `internal/jobpre/pre.go`, `installBinary` (lines ~302-313):
   - `defer src.Close()` becomes `defer func() { _ = src.Close() }()` (read-only).
   - `defer os.Remove(tmp.Name())` becomes `defer func() { _ = os.Remove(tmp.Name()) }()` (best-effort cleanup; after a successful `os.Rename` it is expected to fail).
   - The two `tmp.Close()` calls on the error paths (after a failed `io.Copy` and after a failed `Chmod`) become `_ = tmp.Close()`. The original error is the one to return. The final `tmp.Close()` is already checked.
4. `internal/jobpre/pre_test.go`: in helper `write` (line 42) and at lines 65, 75 and 93, check `os.MkdirAll`. Use `if err := os.MkdirAll(...); err != nil { t.Fatal(err) }`. Where the line is not in a helper that has `t`, use the enclosing test's `t`.
5. `internal/jobpre/pre_test.go`, lines 59-60: check `os.Symlink` the same way, with `t.Fatal`.
6. `internal/jobpre/pre_test.go`, lines 239 and 244 (`TestPreBadSecrets`): check `os.Remove` with `t.Fatal` on error. The file exists at both points, since `f.manifest` and then `write` create it.
7. Run `make fmt lint test`. Other findings in the package, if any, are out of scope. The sibling issues #1006 and #1005 should use the same style: `_ =` for best-effort deferred closes, and checked errors in tests.

### Network inputs
None.

### Test plan
- Existing tests in `internal/jobpre/pre_test.go` (`TestPreBadSecrets` and the others) must still pass unchanged in behaviour. Run `go test ./internal/jobpre/...`, then `make lint test`.
- No new tests are needed. `os.Setenv` failure is not practically reachable; the new error branch is a trivial return.
- Edge case: confirm that `installBinary` still returns the original error on a failed copy or chmod.
- Failure case: `golangci-lint` must report no errcheck findings for `internal/jobpre`.

### Risk
Low. The change is lint-only and local to one package, with no public interface, migration or concurrency change. No protected paths are touched. The only behaviour change is that `os.Setenv` errors are now returned.

### Size
S. Files: `internal/jobpre/pre.go`, `internal/jobpre/pre_test.go`.
