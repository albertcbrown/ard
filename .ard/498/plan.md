# Plan for #498

## Implementation

### Steps
1. In `internal/effects/live.go`, add a doc comment directly above `func (l *Live) CreateIssue` (line 66), starting "CreateIssue": it creates an issue through the wrapped writer and logs the effect with the new issue number. Reason: clears the scanner finding.
2. In the same file, above `func (l *Live) CreateLabel` (line 104), add a comment starting "CreateLabel": it creates a repository label and logs it; it has no issue target (number 0), so it skips the synthetic-target check.
3. In the same file, above `func (l *Live) CreateComment` (line 112), add a comment starting "CreateComment": it posts a comment on issue n, rejects a non-positive n with `ErrSyntheticTarget` before anything is sent, and logs the body length.
4. Leave the other undocumented methods alone, so the change matches the scanner's three fingerprints. Comments only; no code changes.

### Network inputs
None.

### Test plan
- No new tests; comments change no behaviour.
- Run `make lint test` (from CLAUDE.md and the Makefile) and confirm it passes. Run `gofmt -l internal/effects` and confirm no output.
- Check: each comment starts with the method name, with no blank line between it and the declaration.

### Risk
Low. Comments only; no protected paths, interfaces, migrations or concurrency touched.

### Size
S (about 9 changed lines). Files: `internal/effects/live.go`.
