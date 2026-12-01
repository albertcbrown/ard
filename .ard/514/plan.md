# Plan for #514

## Implementation

### Steps
1. `internal/github/http.go` line 421: add above `func (h *HTTP) GetIssue`: `// GetIssue returns issue n (a pull request also answers here). Failures are classified by h.fail with the issue number.`
2. `internal/github/http.go` line 552: add above `func (h *HTTP) GetPR`: `// GetPR returns pull request n, including MergedBy, which list calls omit.`
3. `internal/github/http.go` line 830: add above `func (h *HTTP) GetMergeSettings`: `// GetMergeSettings reads which merge methods (rebase, squash, merge commit) the repository allows.`
Comment-only; no behaviour change. Each comment starts with the method name per go.dev/doc/comment. Line numbers shift by 1 and 2 after each insert; locate by symbol.

### Network inputs
None.

### Test plan
- Run `make lint test` (existing tests must pass unchanged).
- Check `go doc ./internal/github HTTP.GetIssue` (and GetPR, GetMergeSettings) prints the comments.
- Edge: gofmt clean (`make fmt` shows no diff). No new tests needed.

### Risk
Low: comments only, no protected paths, interfaces or behaviour touched.

### Size
S: one file, `internal/github/http.go`, about 3 added lines.
