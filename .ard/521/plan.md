# Plan for #521

## Implementation

### Steps
1. `internal/github/http.go` (~line 457): add above `func (h *HTTP) SearchIssues`: `// SearchIssues runs q as an issue search scoped to this repository (it prepends "repo:owner/name "), returning at most o.Max results (default 100, capped at 1000) sorted by o.Sort and o.Order. Failures go through h.fail.` Reason: the scanner reports it undocumented.
2. `internal/github/http.go` (~line 651): add above `func (h *HTTP) RequiredChecks`: `// RequiredChecks reads the required status checks of the rules that apply to branch, following all pages. When the first page fails because the rules API is unavailable (rulesUnavailable) it returns an empty result with Available false and no error; other failures are errors. Rule types it does not evaluate (workflows, code scanning, required deployments) are listed, sorted, in Unevaluated.`
3. `internal/github/http.go` (~line 975): add above `func (h *HTTP) UpdateBranch`: `// UpdateBranch asks GitHub to merge the base branch into the head branch of pull request n, provided its head is still expectedHeadSHA. A 202 (update queued) is success; a 422 returns an error wrapping ErrConflict.`
4. Run `gofmt -l internal/github` and `make lint test`. Comment-only change; no behaviour change.

### Network inputs
None.

### Test plan
No new tests; comment-only. Run `make lint test` (existing tests in internal/github must pass unchanged). Re-run the docs scanner if available to confirm the three findings clear.

### Risk
Low: comments only, no protected paths, interfaces or behaviour touched.

### Size
S (about 12 added lines). Files: `internal/github/http.go`.
