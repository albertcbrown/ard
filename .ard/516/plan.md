# Plan for #516

## Implementation

### Steps
1. `internal/github/http.go` (~line 486): add above `func (h *HTTP) ListComments` a comment starting `// ListComments returns every comment on issue or pull request n, all pages, oldest first. A non-zero since limits it to comments updated at or after that time.` (matches the `Reader.ListComments` interface in client.go and the `Since` option in the body).
2. `internal/github/http.go` (~line 703): add above `func (h *HTTP) ListCheckRuns` a comment starting `// ListCheckRuns returns the latest check run per check on sha (filter=latest), across all pages.`
3. `internal/github/http.go` (~line 720): add above `func (h *HTTP) ListCommitStatuses` a comment starting `// ListCommitStatuses returns the latest status per context on sha, across all pages. It reads the list endpoint rather than the combined status because only it carries each status's creator. A missing permission is an error (ErrForbidden), never "none".` Keep the existing inline comment inside the body.
4. Comments only: no signature or behaviour change; run `gofmt` on the file.

### Network inputs
None.

### Test plan
- No new tests; comment-only change.
- Run `make lint test` (CLAUDE.md, Makefile); the existing `internal/github` tests must still pass.
- Re-run the docs scanner: the three findings should no longer be reported.

### Risk
Low. Comments only, no protected paths, interfaces or behaviour touched.

### Size
S (about 6 changed lines). Files: `internal/github/http.go`.
