# Plan for #520

## Implementation

### Steps
1. `internal/github/http.go` (above `func (h *HTTP) PinIssue`, ~line 878): add `// PinIssue pins issue n to the repository through the GraphQL pinIssue mutation. It looks the issue up first to get its node id.`
2. `internal/github/http.go` (above `func (h *HTTP) RemoveLabel`, ~line 894): add `// RemoveLabel removes label from issue n. A missing label (404) is not an error, so the call is idempotent.` Match the contract in `client.go:55`.
3. `internal/github/http.go` (above `func (h *HTTP) MergePR`, ~line 989): add a comment starting `// MergePR squash-merges pull request n, guarded by in.SHA ...`. It must say that an empty SHA is rejected and that 405 maps to ErrNotMergeable and 409 to ErrConflict. Read the rest of the function body first so the comment matches the other error cases.
Comments only, so the build passes after each step. Run `gofmt` through `make fmt`.

### Network inputs
None.

### Test plan
No new tests, since behaviour does not change. Run `make lint test`. Check that the docs scanner no longer reports the three findings. Failure case: a comment that does not start with the method name would still be flagged.

### Risk
Low. Comments only, in one file. No protected paths, interfaces, migrations or concurrency are involved.

### Size
S. Touches `internal/github/http.go` only (about 6 lines).
