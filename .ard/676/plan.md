# Plan for #676

## Implementation

### Steps
1. `internal/cli/cmd_version.go` (RunE in `newVersion`): replace `fmt.Fprintf(cmd.OutOrStdout(), "ard %s\n", app.Version)` with `_, err := fmt.Fprintf(...)` and `return err`, so a failed write to stdout surfaces as a command error. Output is unchanged.
2. `internal/cli/run.go` (`Run`, lines ~33 and ~36): the two `fmt.Fprintf(stderr, ...)` calls are last-resort error reporting with nowhere else to report a failure; discard explicitly with `_, _ = fmt.Fprintf(...)` and a one-line comment. Exit codes and text are unchanged.
3. `internal/cli/cli_test.go` (~line 275, "handler can write to env writers"): replace `fmt.Fprint(e.Stdout, "hello stdout")` with `_, err := fmt.Fprint(...)`; `return err`.
4. Run `make lint test`.

### Network inputs
None.

### Test plan
- Existing `internal/cli` tests (version output, `Run` exit codes 0/1/2, "handler can write to env writers") must pass unchanged: `go test ./internal/cli/...`, then `make lint test`.
- Edge: no new test is needed for the version write failure; optionally add a case in `internal/cli/cli_test.go` with a failing writer, expecting a non-zero exit with the error on stderr.
- Lint: the golangci-lint errcheck findings for these three files are gone.

### Risk
Low. No public interface changes, no protected paths, no concurrency. The only behaviour change is that `version` now returns a write error.

### Size
S. Files: internal/cli/cmd_version.go, internal/cli/run.go, internal/cli/cli_test.go.
