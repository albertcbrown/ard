# Plan for #518

## Implementation

### Steps
1. `internal/github/http.go:560`: add above `func (h *HTTP) ListPRs`: `// ListPRs lists pull requests in the repository, filtered by o. State defaults to open; Head is a branch name that the client prefixes with the owner. It returns every page.`
2. `internal/github/http.go:602`: add above `func (h *HTTP) ListReviewComments`: `// ListReviewComments returns all review (line) comments on pull request n, across all pages.`
3. `internal/github/http.go:620`: add above `func (h *HTTP) ListReviews`: `// ListReviews returns all reviews on pull request n, across all pages, oldest first.`
Comments only; no code or signature changes. Run `make fmt lint test`.

### Network inputs
None.

### Test plan
- No new tests; the change is comments only.
- Run `make lint test` (per CLAUDE.md); both must pass unchanged.
- Check: each of the three comments starts with the method name and sits directly above the declaration.

### Risk
Low. Comments only; no protected paths, interfaces, or behaviour change.

### Size
S (about 3 added lines, under 10). Files: `internal/github/http.go`.
