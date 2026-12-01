# Plan for #510

## Implementation

### Steps
1. `internal/github/auth.go` (line 65): add `// Kind reports AuthApp: the client authenticates as a GitHub App installation.` above `func (a *AppAuth) Kind() AuthKind`. Reason: undocumented exported method.
2. `internal/github/types.go` (const block at line ~172, `AuthApp`/`AuthToken`): add a block comment above `const (`, e.g. `// The AuthKind values: AuthApp is GitHub App installation auth, AuthToken is a personal access token.` Reason: undocumented exported const block.
3. `internal/github/errors.go` (line 161): add `// Error returns one safe line of the form "github: <kind>: <detail>".` above `func (e *ConnectError) Error() string`. Reason: undocumented exported method.

Comment-only changes; no behaviour change.

### Network inputs
None.

### Test plan
- Run `make lint test` (must still pass); no new tests since only comments change.
- Optionally `go doc ./internal/github AppAuth.Kind` shows the comment.
- Edge: comments must start with the identifier name where attached to a single declaration, per go.dev/doc/comment.

### Risk
Low: comment-only edits, no protected paths, interfaces, or migrations touched.

### Size
S (about 3-5 changed lines). Files: internal/github/auth.go, internal/github/types.go, internal/github/errors.go.
