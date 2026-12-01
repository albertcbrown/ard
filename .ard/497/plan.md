# Plan for #497

## Implementation

### Steps
1. `internal/effects/dryrun.go` (above `func (d *DryRun) UpdatePR`, line 188): add `// UpdatePR records an update to pull request n's title and/or body (only the non-nil fields of u, redacted) and changes nothing on GitHub.`
2. `internal/effects/live.go` (above `func (l *Live) AddLabels`, line 90): add `// AddLabels adds labels to issue or PR n through the wrapped writer and logs the effect.` Mention that an invalid n is rejected before any call (as `bad` does).
3. `internal/effects/live.go` (above `func (l *Live) Commit`, line 167): add `// Commit commits what is already staged in op.Dir through the git runner. It returns ErrNothingToCommit, logged at info level, when nothing is staged.`
Comment-only; no code changes.

### Network inputs
None.

### Test plan
- No new tests: comments only. Run `make lint test`; `go build ./...` must pass and the docs scanner should no longer report the three findings.

### Risk
Low: comment-only, no protected paths or interfaces touched.

### Size
S. Files: internal/effects/dryrun.go, internal/effects/live.go.
