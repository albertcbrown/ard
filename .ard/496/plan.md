# Plan for #496

## Implementation

### Steps
1. In `internal/effects/dryrun.go`, add a doc comment directly above `func (d *DryRun) UpdateIssue` (line 118), starting with `UpdateIssue`. Say it records the update (only the title, body, state and state reason that are set, with title and body redacted) as an `UpdateIssue` effect and sends nothing to GitHub.
2. In the same file, add a comment above `func (d *DryRun) UpdateIssueBody` (line 136), starting with `UpdateIssueBody`. Say it records a body-only `UpdateIssue` effect by calling `UpdateIssue`.
3. In the same file, add a comment above `func (d *DryRun) UpdateLabel` (line 160), starting with `UpdateLabel`. Say it records an `UpdateLabel` effect for the label `name`, with the new name, color and redacted description, and changes no label on GitHub.
4. Leave the other undocumented methods (PinIssue, AddLabels, RemoveLabel, CreateLabel and so on) alone, because they belong to other scanner findings.
5. Run `gofmt -l internal/effects`, then `make lint test`.

### Network inputs
None.

### Test plan
- No new tests, because comments change no behaviour.
- Run `go test ./internal/effects/...`, then `make lint test`.
- Re-run the docs scanner and check that the three findings are gone.
- Failure case: gofmt or lint complains about comment format. Each comment must be a plain `// Name ...` line directly above the func, with no blank line between.

### Risk
Low. Comment-only change in one file. No protected paths, public interfaces, migrations, security-sensitive code or concurrency are touched.

### Size
S (about 6 changed lines). Files: `internal/effects/dryrun.go`.
