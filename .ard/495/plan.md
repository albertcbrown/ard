# Plan for #495

## Implementation

### Steps
1. `internal/effects/dryrun.go` line 140: add above `func (d *DryRun) PinIssue(ctx context.Context, n int) error` the comment `// PinIssue records a PinIssue effect for issue n; nothing is pinned.` (matches the style of the existing `MergePR` comment).
2. Same file, line 150: above `RemoveLabel`, add `// RemoveLabel records a RemoveLabel effect for the label on issue n; nothing is removed.`
3. Same file, line 216: above `UpdateBranch`, add `// UpdateBranch records an UpdateBranch effect for pull request n with the expected head SHA; the branch is not updated.`
4. Comments only, no code change. Run `make lint test`.

### Network inputs
None.

### Test plan
- No new tests; behaviour is unchanged.
- Run `go build ./internal/effects/ && go test ./internal/effects/` and `make lint test`.
- Re-run the docs scanner, if available, to confirm the three findings no longer appear.

### Risk
Low. Comments only; no protected paths, interfaces or behaviour touched.

### Size
S (about 3 changed lines). Files: `internal/effects/dryrun.go`.
