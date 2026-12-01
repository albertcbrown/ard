# Plan for #524

## Implementation

### Steps
1. `internal/github/errors.go` (~line 65): add above `func (e *RepoMovedError) Error() string` the comment `// Error implements the error interface. It names the old and new repository when the move was resolved, and the redirect location otherwise.` Reason: scanner finding on the undocumented exported method.
2. `internal/github/errors.go` (~line 72): add above `func (e *RepoMovedError) Unwrap() error` the comment `// Unwrap returns ErrRepoMoved so errors.Is(err, ErrRepoMoved) matches.`
3. `internal/github/types.go` (~line 19): add above the `const (` block holding `StateOpen`, `StateClosed`, `StateAll` a comment starting with the first name, e.g. `// StateOpen, StateClosed and StateAll are the values of State. StateAll is valid only as a list filter.` A block comment documents every name in it.

Comments only; no code behaviour changes.

### Network inputs
None.

### Test plan
- No new tests: comment-only change. Run `make lint test` (CLAUDE.md, Makefile); both must pass unchanged.
- Check: `go doc ./internal/github RepoMovedError.Error` and `go doc ./internal/github StateOpen` show the new text.
- Failure case: a comment not starting with the declared name fails the docs scanner and revive-style lint; follow Go doc conventions.

### Risk
Low. Comments only; no protected paths, public interfaces, migrations, security code or concurrency touched.

### Size
S. Files: `internal/github/errors.go`, `internal/github/types.go` (about 4 changed lines).
