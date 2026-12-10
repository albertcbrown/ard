# Plan for #678

## Implementation

### Steps
1. `internal/committer/request.go`, `readSrc` (line ~142): replace `defer f.Close()` with `defer func() { _ = f.Close() }()`. The file is opened read-only, so a close error carries no data-loss risk and `readSrc` has already returned its result; the explicit discard satisfies errcheck without changing behaviour.
2. `internal/committer/init_test.go`, `TestInitDryRun` (line ~248): replace `defer d.Close()` with `t.Cleanup(func() { if err := d.Close(); err != nil { t.Errorf("close dry-run effects: %v", err) } })`, so a close failure is reported in the test.
3. Run `make lint test`.

### Network inputs
None.

### Test plan
- No new cases. Existing `TestInitDryRun` (`internal/committer/init_test.go`) and the readSrc tests in the committer package must still pass.
- Command: `make lint test` (or `go test ./internal/committer/`). Lint must report no errcheck findings in internal/committer.
- Edge: confirm `d.Close()` returns nil in the dry-run test; if it does not, report that rather than discarding the error.

### Risk
Low. Behaviour is unchanged, there are no public interface changes, and no protected paths, migrations or concurrency are involved.

### Size
S. Files: `internal/committer/request.go`, `internal/committer/init_test.go`.
