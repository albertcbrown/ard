# Plan for #522

## Implementation

### Steps
1. `internal/github/http.go` (line 864): add above `func (h *HTTP) UpdateIssue` a comment starting `// UpdateIssue edits issue n: it sets the title and body from u and, when set, its state and state reason (close with reason, reopen). Errors are mapped through h.fail.`
2. `internal/github/http.go` (line 910): add above `func (h *HTTP) UpdateLabel` a comment starting `// UpdateLabel edits the label called name with the name, colour and description from l; an empty l.Name keeps name.`
3. `internal/github/http.go` (line 938): add above `func (h *HTTP) UpdatePR` a comment starting `// UpdatePR edits the title and body of pull request n from u.`
4. Run `make fmt` and `make lint test`. No behaviour changes.

### Network inputs
None.

### Test plan
No new tests; comments only. Run `make lint test` (existing suite in internal/github must still pass). Failure case: lint reports an undocumented export or a comment not starting with the symbol name.

### Risk
Low. Comment-only change; no protected paths, interfaces or migrations touched.

### Size
S. Files touched: `internal/github/http.go`.
