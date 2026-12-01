# Plan for #502

## Implementation

### Steps
1. `internal/effects/live.go`, above `func (l *Live) UpdateIssue` (line 71): add `// UpdateIssue applies u to issue n after rejecting a zero or synthetic number (ErrSyntheticTarget), then logs the effect.`
2. `internal/effects/live.go`, above `func (l *Live) UpdateIssueBody` (line 79): add `// UpdateIssueBody replaces the body of issue n with body; it calls UpdateIssue, so it gets the same target check and logging.`
3. `internal/effects/live.go`, above `func (l *Live) UpdateBranch` (line 148): add `// UpdateBranch asks GitHub to merge the base branch into the head of pull request n, only if the head is still expectedHeadSHA. It rejects a zero or synthetic number.`
Comments only; no code change. Reason: each comment must start with the method name (go.dev/doc/comment).

### Network inputs
None.

### Test plan
- No new tests: comments only. Run `make lint test`; also `gofmt -l internal/effects` must print nothing.
- Re-run the docs scanner: the three findings should no longer be reported.

### Risk
Low. Comments only; no protected paths, interfaces or behaviour touched.

### Size
S. Files touched: `internal/effects/live.go` (about 3 lines).
