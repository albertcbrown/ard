# Plan for #504

## Implementation

### Steps
1. `internal/executor/executor.go` (~line 39): add a doc comment directly above `type Job struct`, starting "Job describes one unit of work for an Executor: ..." (what the fields describe: the repo, ref, role, inputs, network and timeout). Comment only; no code change.
2. `internal/executor/executor.go` (~line 198): add a comment above the `const (` block holding `Combined` and `Stdout`, starting "Combined and Stdout select which log stream Logs reads: ..." (Combined = stdout and stderr merged, Stdout = stdout only; check against the Logs implementation before wording it).
3. `internal/executor/errors.go` (line 6): add a comment above `var (` starting "ErrInvalidJob and the errors below are the sentinel errors the executor returns; match them with errors.Is." Leave the existing per-name comments as they are.

### Network inputs
None.

### Test plan
- No new tests: comments only. Run `make lint test` (also `go build ./...`); both must pass unchanged.
- Re-run the docs scanner if available; the three findings should clear.
- Edge case: gofmt must stay clean (`make fmt`), and the comment must not break the grouping of the existing inline comments in errors.go.

### Risk
Low. Comments only, no behaviour or interface change, no protected paths.

### Size
S. Files: internal/executor/executor.go, internal/executor/errors.go.
