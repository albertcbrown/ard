# Plan for #553

## Implementation

### Steps
1. `internal/tarball/errors.go` (line 21, method `(*Error).Error`): add a doc comment directly above it, e.g. `// Error returns "tarball: <Why>", followed by ": <Entry>" when Entry is not empty.` The comment must start with `Error`. No code changes; this satisfies the docs scanner finding.

### Network inputs
None.

### Test plan
- No new tests; behaviour is unchanged. Run `make lint test` (and `go build ./...`); `internal/tarball` tests must still pass.
- Edge: `gofmt` must be clean (`make fmt`).

### Risk
Low: a comment-only change in one non-protected file, with no interface or behaviour change.

### Size
S (about 1 changed line). Files: `internal/tarball/errors.go`.
