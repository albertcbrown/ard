# Plan for #512

## Implementation

### Steps
1. `internal/github/http.go` (line ~852, `HTTP.CreateIssue`): add a doc comment directly above the func, starting "CreateIssue creates an issue with the given title and body, adding the labels when any are set, and returns it." No code change.
2. `internal/github/http.go` (line ~902, `HTTP.CreateLabel`): add "CreateLabel creates a label with the given name, color and description. It returns an error wrapping ErrConflict when the label already exists."
3. `internal/github/http.go` (line ~926, `HTTP.CreatePR`): add "CreatePR opens a pull request from in.Head into in.Base, as a draft when in.Draft is set, and returns it."
4. Run `make fmt lint test`.

### Network inputs
None.

### Test plan
- No behaviour change, so no new tests. Run `make lint test`; existing cases in `internal/github/http_test.go` (CreateIssue, CreatePR, CreateLabel conflict) must still pass.
- Edge: each comment starts with the method name (Go doc convention); the docs scanner should no longer report the three findings.

### Risk
Low. Comments only, no protected paths, interfaces or behaviour touched.

### Size
S. File touched: `internal/github/http.go` (about 3 to 6 lines).
