# Plan for #525

## Implementation

### Steps
1. `internal/github/auth.go`: add doc comments directly above the three exported `TokenAuth` methods, each starting with the method name. No code changes.
   - `Kind` (line ~234): `// Kind reports AuthToken.`
   - `Transport` (line ~236): `// Transport returns a RoundTripper that sets the Authorization header to the bearer token on a clone of each request. base defaults to http.DefaultTransport. It returns ErrNoCredentials when the token is empty.`
   - `Token` (line ~251): `// Token returns the token value. The context is unused.`
   The comments must not include any token value.
2. Run `make fmt lint test`.

### Network inputs
None.

### Test plan
- No new tests; behaviour is unchanged.
- Run `make lint test` (existing tests in `internal/github`).
- Optionally `go doc ./internal/github TokenAuth` shows all three comments.
- Failure case: lint or gofmt complaints about comment form; fix the wording.

### Risk
Low. Comment-only change in one file, not a protected path, no interface change.

### Size
S. Files touched: `internal/github/auth.go` (about 6 lines).
