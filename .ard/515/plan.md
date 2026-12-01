# Plan for #515

## Implementation

### Steps
1. `internal/github/http.go`, above `func (h *HTTP) Identity` (line 372): add `// Identity returns the authenticated actor, resolving it on first use and caching it afterwards. For App auth it returns the app's bot user (slug + "[bot]"); for token auth it returns the token's user.` Reason: documents the cached, per-auth-kind behaviour (see `Identity` in `client.go:11`).
2. `internal/github/http.go`, above `func (h *HTTP) GetPermission` (line 541): add `// GetPermission returns login's permission level on the repository. A 404 from GitHub is reported as Level "none" with a nil error.`
3. `internal/github/http.go`, above `func (h *HTTP) GetVariable` (line 838): add `// GetVariable reads an Actions repository variable. found is false, with a nil error, when the variable does not exist.`
4. Run `make fmt lint test`. No code behaviour changes.

### Network inputs
None.

### Test plan
- No new tests: comment-only change. Run `make lint test`; existing tests in `internal/github` must pass unchanged.
- Check: re-run the docs scanner; the three findings should clear. Edge case: each comment starts with the method name (Go doc convention).

### Risk
Low. Comments only; no protected paths, interfaces, migrations or concurrency touched.

### Size
S (about 6 changed lines). Files: `internal/github/http.go`.
