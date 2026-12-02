# Plan for #537

## Implementation

### Steps
1. In `internal/github/fake/fake.go`, directly above `func (f *Fake) UpdatePR(ctx context.Context, n int, u github.PRUpdate) error` (line 1017), add a doc comment starting with the name, for example: `// UpdatePR sets the title and body of pull request n from the non-nil fields of u and bumps its UpdatedAt. It returns an error wrapping github.ErrNotFound when n does not exist or is not a pull request.` Wrap lines to match neighbouring comments. Reason: the docs scanner reports the exported method as undocumented. No code change.

### Network inputs
None.

### Test plan
- No new tests; behaviour is unchanged. Run `make lint test` (CLAUDE.md) and confirm it passes.
- Optionally run `go doc ./internal/github/fake Fake.UpdatePR` to confirm the comment shows.
- Edge case: the comment must start with `UpdatePR` and sit with no blank line before the declaration.

### Risk
Low. Comment only, no public interface, migration, concurrency or security change. No protected path is touched.

### Size
S (about 3 changed lines). Files: `internal/github/fake/fake.go`.
