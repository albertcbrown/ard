# Plan for #488

## Implementation

### Steps
1. Edit `internal/committer/errors.go`, above `func (e *GuardError) Error() string` (line 44). Add a doc comment starting with the name: `// Error implements the error interface. It lists each offending path with its reason, prefixed "committer: path guard: " and separated by "; ".` This clears the first finding.
2. In the same file, above `func (e *GuardError) Unwrap() error` (line 52), add: `// Unwrap returns ErrGuard, so errors.Is(err, ErrGuard) matches a *GuardError.` This clears the second finding.
3. Run `gofmt -l internal/committer`, then `make lint test`. The change only adds comments, so behaviour is unchanged.

### Network inputs
None.

### Test plan
- No new tests, because the change is comment-only.
- Run `make lint test`, which must pass, and `go doc ./internal/committer GuardError.Error`, which must show the new text.
- Edge case: confirm `Error` keeps the same output, with no code lines changed (`git diff` shows only `//` lines).
- Failure case: if the docs scanner still reports either finding, check that each comment starts with the method name and sits directly above the declaration, with no blank line between.

### Risk
Low. The change is comments only in one file. It touches no protected path, public interface behaviour, migration, security-sensitive code or concurrency.

### Size
S, about 4 changed lines. File touched: `internal/committer/errors.go`.
