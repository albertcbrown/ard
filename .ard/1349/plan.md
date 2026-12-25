# Plan for #1349

## Implementation

### Steps
1. `internal/executor/errors.go`, line 39: add the doc comment `// Error returns ErrDockerUnavailable's text, followed by ": " and Reason when Reason is not empty.` directly above `func (e *DockerUnavailableError) Error() string`. This documents the undocumented exported method the docs scanner reported. Change no code.

### Network inputs
None.

### Test plan
- No new test: this is a comment-only change.
- Run `make lint test`. Expected: both pass with no behaviour change.
- Edge case: gofmt must not reformat the file (`make fmt` leaves no diff).

### Risk
Low. It is a comment only. `internal/executor/errors.go` is not a protected path, and the change touches no public interface behaviour, migrations, security-sensitive code or concurrency. Open issue #1319 names other files in `internal/executor/` but not `errors.go`.

### Size
S (about 1 changed line). Files touched: `internal/executor/errors.go`.
