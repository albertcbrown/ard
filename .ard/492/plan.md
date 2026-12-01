# Plan for #492

## Implementation

### Steps
1. `internal/effects/dryrun.go`, directly above `func (d *DryRun) CreateIssue` (line ~105), add: `// CreateIssue records the issue it would create and returns it with a synthetic number and a dry-run:// URL; nothing is sent to GitHub.`
2. Same file, above `func (d *DryRun) AddLabels` (~145), add: `// AddLabels records the labels it would add to issue n; no label is changed.`
3. Same file, above `func (d *DryRun) CreateComment` (~165), add: `// CreateComment records the comment it would post on issue n, with the body redacted in the log, and returns a Comment with a synthetic ID.`
4. Touch only these three methods; other undocumented DryRun methods belong to other scanner issues. No behaviour change.

### Network inputs
None.

### Test plan
- No new tests: comment-only change. Run `make lint test` (includes `go test ./internal/effects/...`); both must pass unchanged.
- Check with `go doc ./internal/effects DryRun.AddLabels` (and the other two) that each doc starts with the method name.

### Risk
Low. Comment-only edit in one non-protected file; no interface, migration or concurrency impact.

### Size
S (about 3 changed lines). Files: `internal/effects/dryrun.go`.
