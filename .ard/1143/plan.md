# Plan for #1143

## Implementation

### Steps
1. `internal/configcmd/config_test.go`, `TestCheckAgentImage` (line ~385): change the closure `run` from `func() (error, string, string)` to `func() (string, string, error)`, and its final line to `return logs.String(), stderr.String(), err`. Reason: staticcheck ST1008 wants error last.
2. Same function, update both call sites (lines ~393 and ~397): `if _, _, err := run(); err == nil || !errors.Is(err, executor.ErrImageRef) {` and `logs, errs, err := run()`. The `err` names stay, so the later `if err != nil` and `logs`/`errs` uses are unchanged.

### Network inputs
None.

### Test plan
- Existing `TestCheckAgentImage` in `internal/configcmd/config_test.go`: tag ref `ard-agent:dev` gives `executor.ErrImageRef`; digest ref `sha256:0123456789ab` passes with no host warning. Behaviour must be unchanged.
- Run `go test ./internal/configcmd/` and `make lint test`; the ST1008 finding should be gone.

### Risk
Low. Test-only, one closure local to one test; no protected paths, public interfaces or concurrency touched.

### Size
S (about 4 changed lines). Files: `internal/configcmd/config_test.go`.
