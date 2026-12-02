# Plan for #551

## Implementation

### Steps
1. `internal/state/store.go` (line ~30): add a comment directly above `var (` that starts with the first name: `// ErrNotFound, ErrConflict and ErrNotRunning are the sentinel errors returned by Store methods; callers compare them with errors.Is.` A block comment documents every name in the block. Reason: the scanner reports the undocumented var block.
2. `internal/state/jobs.go` (line ~19): add a comment directly above `const (` that starts with `StatusRunning`: `// StatusRunning, StatusDone and StatusFailed are the values a Job's Status takes: a job is running until it closes out as done or failed.` Reason: the scanner reports the undocumented const block.
3. Run `gofmt -l internal/state` and `make lint test`.

### Network inputs
None.

### Test plan
- No new tests: comment-only change, so behaviour is unchanged.
- Run `go test ./internal/state/...` and then `make lint test`; both must pass.
- Failure case: `gofmt -l internal/state` must list nothing.

### Risk
Low. Comments only. No protected paths, interfaces, migrations or concurrency touched.

### Size
S (about 4 changed lines). Files: `internal/state/store.go`, `internal/state/jobs.go`.
