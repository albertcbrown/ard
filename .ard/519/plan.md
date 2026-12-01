# Plan for #519

## Implementation

### Steps
1. `internal/github/http.go` (line ~507): add above `func (h *HTTP) ListTimeline` a comment starting `// ListTimeline returns every timeline event of issue or PR n, oldest first, following all pages.`
2. `internal/github/http.go` (line ~782): add above `func (h *HTTP) ListRulesets` a comment starting `// ListRulesets returns the repository's active branch rulesets, fetching each one in full because the list omits bypass actors, conditions and rules.` (match the wording in `client.go` lines 35-38).
3. `internal/github/http.go` (line ~943): add above `func (h *HTTP) MarkReady` a comment starting `// MarkReady takes pull request n out of draft through the GraphQL markPullRequestReadyForReview mutation, looking up its node ID first.`
Comments only; no behaviour change.

### Network inputs
None.

### Test plan
- No new tests; comments only. Run `make lint test` (must pass). Re-run the docs scanner to confirm the three findings clear.

### Risk
Low: comment-only change in one file, no protected paths or interfaces touched.

### Size
S: one file, `internal/github/http.go`, about 6 added lines.
