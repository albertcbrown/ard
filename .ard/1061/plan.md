# Plan for #1061

## Implementation

### Steps
1. `internal/setupcmd/keyfile.go` (lines ~50, 54): the two error-path `f.Close()` calls become `_ = f.Close()`; the original error is the one being returned, so the close error is deliberately discarded. Leave the final `if err := f.Close()` as is.
2. `internal/setupcmd/convert.go` (line 54) and `internal/setupcmd/createapp.go` (line ~200): `defer resp.Body.Close()` becomes `defer func() { _ = resp.Body.Close() }()` (the repo's existing idiom, e.g. internal/reviewer/aid.go).
3. Output writes to CLI writers, with the error deliberately discarded as `_, _ = fmt.Fprintf(...)` / `_, _ = fmt.Fprintln(...)`; the output text must not change:
   - `internal/setupcmd/cmd.go:167` (`ask`)
   - `internal/setupcmd/createapp.go`: lines 105, 121, 123, 145, 148, 150, 154, 162, 164
   - `internal/setupcmd/report.go`: lines 54, 58, 62, 65
   - `internal/setupcmd/setup.go:69`
4. `internal/setupcmd/cmd_test.go` (lines 186, 187, 199, 209): `defer r.Close()` / `defer w.Close()` become `defer func() { _ = r.Close() }()` (same for w); bare `f.Close()` becomes `_ = f.Close()`. Line 199 closes `f` on purpose for the "closed" case, so keep it a plain statement with a discard.
5. `internal/setupcmd/createapp_test.go` (lines 108, 116, 124, 133, 145, 278, 285, 331, 334): bare `x.Body.Close()` becomes `_ = x.Body.Close()`.
6. Run `gofmt`/`make fmt`, then `make lint test`; confirm no errcheck findings remain in internal/setupcmd. Line numbers come from the scan, so re-run `make lint` to catch any the list missed.

### Network inputs
None.

### Test plan
- Existing tests in `internal/setupcmd` (cmd_test.go, createapp_test.go, report and setup tests) must pass unchanged, which shows the output text is identical. Command: `make lint test` (or `go test ./internal/setupcmd/...`).
- No new tests: the change adds no behaviour. Edge case: the "closed" subtest in TestConfirm must still behave the same. Failure case: `make lint` must report no errcheck findings for the package.

### Risk
Low. It changes no behaviour or interface, touches no protected path from merge.protected_paths, and involves no migration, security-sensitive logic or concurrency. The only judgement is discarding write errors on CLI output, consistent with existing repo style.

### Size
S to M (about 40 changed lines, mostly one-line edits). Files: internal/setupcmd/cmd.go, cmd_test.go, convert.go, createapp.go, createapp_test.go, keyfile.go, report.go, setup.go.
