# Plan for #931

## Implementation

### Steps
1. `internal/executor/local/proc_unix.go`, goroutine after `cmd.Wait()` (~lines 167-169): replace `syscall.Kill(-hh.PID, syscall.SIGKILL)`, `logf.Close()`, `outf.Close()` with explicit discards `_ = syscall.Kill(...)`, `_ = logf.Close()`, `_ = outf.Close()`, keeping the existing comment and adding a short note that this is best-effort cleanup (the process group may already be gone, ESRCH).
2. Same file, `Start` error paths (~lines 123, 131-132): `_ = logf.Close()` and `_ = outf.Close()`; the original error is returned, so close errors add nothing.
3. Same file, `(*Local).stop` (~lines 200 and 225): `_ = syscall.Kill(-h.PID, syscall.SIGTERM)` and `_ = syscall.Kill(-h.PID, syscall.SIGKILL)`; the process may already have exited. Behaviour is unchanged.
4. `internal/executor/local/misc_test.go` (~line 61): wrap in the existing helper: `mustOK(t, os.Chmod(filepath.Join(dir, "prompt.txt"), 0o755))`.
5. `internal/executor/local/sidecar_test.go`:
   - ~line 64: `if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil { t.Fatal(err) }`.
   - ~lines 180 and 293 (`filepath.WalkDir`): capture the result, `if err := filepath.WalkDir(...); err != nil { t.Fatal(err) }`. The callback already calls `t.Fatal` on its own err in the first case.
   - ~line 386: `if err := json.Unmarshal(b, &m); err != nil { t.Fatal(err) }`.
6. Run `make fmt lint test`. Check that `golangci-lint` reports no remaining errcheck findings in `internal/executor/local`, including any other call sites with the same pattern.

### Network inputs
None.

### Test plan
- No new tests: behaviour is unchanged. Existing tests in `internal/executor/local` (`go test ./internal/executor/local/...`, then `make lint test`) must pass.
- Failure cases: the test-side checks now fail the test when `os.Chmod`, `os.MkdirAll`, `WalkDir` or `json.Unmarshal` errors, which they previously ignored.
- Edge case: confirm the cleanup paths (kill of an already-exited process group) still do not turn into errors.

### Risk
Low. Production changes only make existing ignored errors explicit and keep best-effort semantics. No protected paths, public interfaces, migrations or concurrency changes (the process-lifecycle code is touched only by `_ =` assignments).

### Size
S. Files: `internal/executor/local/proc_unix.go`, `internal/executor/local/misc_test.go`, `internal/executor/local/sidecar_test.go`.
