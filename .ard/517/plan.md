# Plan for #517

## Implementation

### Steps
1. `internal/github/http.go` line 429, above `func (h *HTTP) ListIssues`: add a doc comment starting "ListIssues ...". Say it returns issues of the repository, defaulting the state to `StateOpen`, filtering by `o.Labels` (AND) and `o.Since`, skipping pull requests unless `o.IncludePRs`, paging 100 at a time and stopping at `o.Max` when it is above 0. Errors go through `h.fail`.
2. Same file, line 524, above `ListLabels`: add "ListLabels returns every label of the repository, following all pages."
3. Same file, line 585, above `ListPRFiles`: add "ListPRFiles returns every file changed by pull request n, following all pages."
4. Comments only, no code change. Run `gofmt -l internal/github` and `make lint test`.

### Network inputs
None.

### Test plan
No new tests; behaviour is unchanged. Run `make lint test`, which includes the existing `TestListIssuesPaginatesFiltersPRsAndSendsParams` in `internal/github/http_test.go`. Then re-run the docs scanner to confirm all three findings clear.

### Risk
Low. Comments only, in one file. It is not a protected path and touches no public interface behaviour.

### Size
S. Touches `internal/github/http.go` only, about 10 added lines.
