# Plan for #511

## Implementation

### Steps
1. `internal/github/http.go` (~line 762): add above `func (h *HTTP) AppID(ctx, slug string) (int64, error)` the comment `// AppID resolves an App's numeric id from its slug by calling GetApp and returning its ID.`
2. `internal/github/http.go` (~line 886): add above `AddLabels` the comment `// AddLabels adds the labels to issue n. It does nothing when labels is empty.` (check the body first and reword to match what it really does, e.g. creation of missing labels).
3. `internal/github/http.go` (~line 918): add above `CreateComment` the comment `// CreateComment posts body as a new comment on issue n and returns the created Comment.`
Comments only; each starts with the method name; no behaviour change. Line numbers are approximate.

### Network inputs
None.

### Test plan
- No new tests. Run `make lint test` (also `go build ./...`); all must pass unchanged.
- Re-run the docs scanner: the three findings should disappear.

### Risk
Low: comment-only change in a non-protected file.

### Size
S. Files touched: `internal/github/http.go`.
