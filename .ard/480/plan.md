# Plan for #480

## Implementation

### Steps
1. In `internal/cli/app.go` (lines 134-135), add a doc comment directly above each method, starting with its name:
   - `// Error returns the message of the wrapped error, so ExitError prints as its cause.`
   - `// Unwrap returns the wrapped error so errors.Is and errors.As see through ExitError.`
   No code changes. Reason: the docs scanner reports both as undocumented exported methods.

### Network inputs
None.

### Test plan
- No new tests; comments only. Run `make lint test` (must pass unchanged).
- Confirm `gofmt` leaves the file unchanged (`make fmt`).
- Edge: comments must sit directly above the declarations with no blank line.

### Risk
Low. Comment-only change, no public interface or behaviour change, no protected paths.

### Size
S, one file: `internal/cli/app.go` (about 2 lines added).
