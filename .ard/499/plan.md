
## Implementation

### Steps
1. `internal/effects/live.go:120`: add a doc comment above `func (l *Live) CreatePR`, starting "CreatePR opens a pull request through the GitHub writer and logs the effect with the new PR number."
2. `internal/effects/live.go:139`: add a doc comment above `Live.CreateReview`, starting "CreateReview posts a review on pull request n and returns its id; it rejects an invalid number before calling GitHub."
3. `internal/effects/live.go:163`: add a doc comment above `Live.DeleteBranch`, starting "DeleteBranch deletes the named branch from the repository and logs the effect."
Comments only; no code changes. Match the tone of neighbouring comments in the file.

### Network inputs
None.

### Test plan
- `go build ./...` and `go vet ./internal/effects/` pass.
- `make lint test` passes (existing tests in internal/effects unchanged).
- Re-run the docs scanner: the three findings no longer appear.

### Risk
Low: comment-only change in one file, not a protected path, no interface or behaviour change.

### Size
S (about 6 changed lines). Files: `internal/effects/live.go`.
