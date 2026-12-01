# Plan for #523

## Implementation

### Steps
1. `internal/github/errors.go` (`RateLimitError.Error`, about line 36): add a doc comment directly above the method, e.g. `// Error implements error. It names the limit kind (primary or secondary) and, when ResetAt is set, the reset time in UTC.` Reason: the finding is an undocumented exported method.
2. `internal/github/errors.go` (`HTTPError.Error`, about line 53): add `// Error implements error. It reports the HTTP status and message.`
3. `internal/github/types.go` (const block starting `ReasonCompleted`, about line 28): add a block comment above `const (`, e.g. `// The Reason constants are the values of StateReason: why an issue was closed or reopened.` Comment only; no behaviour change.
4. Run `make lint test`.

### Network inputs
None.

### Test plan
- No new tests: comments only. Run `make lint test`; it must pass unchanged.
- Check that `go vet ./internal/github/` and `gofmt -l internal/github` report nothing.

### Risk
Low. Comments only. No protected paths, public interfaces, migrations or security-sensitive code are changed.

### Size
S, under 10 changed lines. Files: `internal/github/errors.go`, `internal/github/types.go`.
