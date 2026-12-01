# Plan for #500

## Implementation

### Steps
1. `internal/effects/live.go:39`: add `// DryRun reports false: Live performs effects for real.` above `func (l *Live) DryRun() bool` (mirrors `DryRun.DryRun` in dryrun.go:67 which returns true).
2. `internal/effects/live.go:132`: add `// MarkReady marks pull request n ready for review through the GitHub writer and logs the effect.` above `func (l *Live) MarkReady`. It rejects an invalid n via `bad`.
3. `internal/effects/live.go:155`: add `// MergePR merges pull request n with the given input through the GitHub writer, logs the effect and returns the merge result.` above `func (l *Live) MergePR`. It rejects an invalid n via `bad`.
Comment-only; no behaviour change. Re-check line numbers before editing.

### Network inputs
None.

### Test plan
- No new tests: comments only. Run `make lint test` (or `go build ./... && go test ./internal/effects/`) and confirm they pass.
- Confirm the docs scanner no longer reports the three findings (each comment starts with the method name).

### Risk
Low: comment-only change in one non-protected file.

### Size
S (about 3 changed lines). Files: `internal/effects/live.go`.
