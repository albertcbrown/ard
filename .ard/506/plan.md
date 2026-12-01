# Plan for #506

## Implementation

### Steps
1. `internal/executor/kube/api/client.go` (line 24): add a doc comment directly above `func (e *StatusError) Error() string`, for example `// Error formats the status code, reason and message as "kube: status <code> <reason>: <message>".` It must start with `Error`, to satisfy the docs scanner. Do not change the body.

### Network inputs
None.

### Test plan
- No new tests: comment-only change with no behaviour change.
- Run `make lint test` (existing command from CLAUDE.md and the Makefile). `go test ./internal/executor/kube/api/...` is enough for a targeted check.
- Failure case: if lint complains about the comment, check that it begins with the method name.

### Risk
Low. Comment-only change; no protected paths, public interface, migration, security or concurrency impact.

### Size
S, about 1 changed line. Files: `internal/executor/kube/api/client.go`.
