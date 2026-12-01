# Plan for #513

## Implementation

### Steps
1. `internal/github/http.go`, above `func (h *HTTP) GetApp` (line 767): add `// GetApp reads an App's public data (GET /apps/{slug}), including the permissions it requests.` The text matches the interface comment in `client.go:41`.
2. `internal/github/http.go`, above `func (h *HTTP) CreateReview` (line 951): add `// CreateReview posts a COMMENT review on pull request n, with optional body, commit SHA and inline comments (side defaults to RIGHT), and returns the review id.`
3. `internal/github/http.go`, above `func (h *HTTP) DeleteBranch` (line 1010): add `// DeleteBranch deletes the branch ref; a branch that is already gone is not an error.`
4. Run `make lint test`. Only comments change, so there is no behaviour change.

### Network inputs
None.

### Test plan
- No new tests: only comments change. Run `make lint test` (existing suite in `internal/github` must still pass).
- Re-run the docs scanner and confirm the three findings are no longer reported.

### Risk
Low. Comments only, no public interface change, and no protected paths touched.

### Size
S. Files touched: `internal/github/http.go` (about 3 added lines).
