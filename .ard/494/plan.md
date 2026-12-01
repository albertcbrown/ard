# Plan for #494

## Implementation

### Steps
1. `internal/effects/dryrun.go` (~line 67): add above `func (d *DryRun) DryRun() bool` the comment `// DryRun reports true: this Effects implementation never touches GitHub.` (reason: finding for DryRun.DryRun).
2. `internal/effects/dryrun.go` (~line 200): add above `func (d *DryRun) MarkReady(ctx context.Context, n int) error` the comment `// MarkReady logs and records a MarkReady effect for pull request n; nothing is changed on GitHub.`
3. `internal/effects/dryrun.go` (~line 227): add above `func (d *DryRun) DeleteBranch(ctx context.Context, branch string) error` the comment `// DeleteBranch logs and records a DeleteBranch effect for branch; nothing is deleted.`
Comments only; no signatures or behaviour change. Match the style of neighbouring comments (e.g. MergePR).

### Network inputs
None.

### Test plan
- No new tests; behaviour is unchanged.
- Run `make lint test` (also `go build ./...`); expect pass and that the docs scanner no longer reports the three findings.
- Failure case: gofmt/lint complaints about comment form; each comment must start with the method name.

### Risk
Low. Comment-only change in one file; no protected paths, interfaces, migrations or concurrency touched.

### Size
S (about 3 changed lines). Files: `internal/effects/dryrun.go`.
