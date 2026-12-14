# Plan for #977

## Implementation

### Steps
1. `internal/initcmd/initcmd.go`, every `fmt.Fprintf`/`fmt.Fprintln` to `e.Stdout`/`e.Stderr` (lines ~211, 222, 260, 277, 279, 281, 291, 295, 315): prefix with `_, _ =`, as `internal/configcmd/config.go` already does. Console write errors are not actionable. Output stays the same.
2. `internal/initcmd/initcmd.go:91` (`defer c.Close()` on the dry-run effects in the permission-check closure): change to `defer func() { _ = c.Close() }()`. The check is read-only, so the close error is discarded on purpose; add a short comment.
3. `internal/initcmd/initcmd.go:160` (`defer d.Close()`): same `defer func() { _ = d.Close() }()` form.
4. `internal/initcmd/initcmd.go:176` (`defer os.RemoveAll(tmp)`): change to `defer func() { _ = os.RemoveAll(tmp) }()`. It is best-effort cleanup of a temp dir.
5. `internal/initcmd/local.go`, every `fmt.Fprintf`/`fmt.Fprintln` (lines ~63, 103, 105, 107, 113, 115, 116, 118, 119): prefix with `_, _ =`.
6. `internal/initcmd/local.go:192`: `defer os.Remove(tmp.Name())` becomes `defer func() { _ = os.Remove(tmp.Name()) }()`. It is cleanup after rename and has no effect on success.
7. `internal/initcmd/local.go:198` and `:202` (`tmp.Close()` on the error paths after a failed Write or Chmod): change to `_ = tmp.Close()`. The original write error is the one to return. The final `tmp.Close()` at ~205 is already checked.
8. Run `make fmt lint test`. Re-check line numbers against the current file, since they may have shifted.

### Network inputs
None.

### Test plan
- Existing tests in `internal/initcmd/*_test.go` must pass unchanged (`go test ./internal/initcmd/`, then `make lint test`).
- Expected: no errcheck findings in `internal/initcmd`; stdout and stderr output and exit codes are identical.
- No new tests are needed, since the change does not alter behaviour. Edge cases: the write-error paths in `local.go` still return the original error.

### Risk
Low. No behaviour change and no protected paths. Not security-sensitive, no public interface change, no concurrency change.

### Size
S (about 30 changed lines). Files: `internal/initcmd/initcmd.go`, `internal/initcmd/local.go`.
