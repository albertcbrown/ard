# Plan for #529

## Implementation

### Steps
1. `internal/github/fake/fake.go` (line 490): add `// GetIssue returns a copy of issue n, or an error wrapping github.ErrNotFound-style lookup failure from the store when n does not exist.` directly above `func (f *Fake) GetIssue`. Keep it accurate to the body (`f.s.get(n)` error is wrapped with "github: get issue").
2. Same file (line 647): add `// GetPR returns a copy of pull request n. It wraps github.ErrNotFound when n is missing or is an issue rather than a PR.` above `func (f *Fake) GetPR`.
3. Same file (line 798): add `// GetMergeSettings returns the repository merge settings held by the fake.` above `func (f *Fake) GetMergeSettings`.
4. Run `gofmt -l internal/github/fake`, then `make lint test`.

### Network inputs
None.

### Test plan
- No new tests; comment-only change with no behaviour difference.
- Run `make lint test`; all must pass. Re-running the docs scanner should no longer report the three findings.
- Edge: each comment must begin with the method name and sit directly above the declaration, with no blank line.

### Risk
Low. Comment-only edit in a test fake; no public interface, migration, security or concurrency change. No protected paths touched.

### Size
S (about 3 changed lines). Files: `internal/github/fake/fake.go`.
