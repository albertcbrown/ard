# Plan for #503

## Implementation

### Steps
1. `internal/effects/live.go` (line ~108): add a doc comment directly above `func (l *Live) UpdateLabel`, starting with `UpdateLabel`, e.g. `// UpdateLabel renames or edits the repository label called name to match lb, and logs the outcome.` Reason: clears the docs finding.
2. `internal/effects/live.go` (line ~125): add a doc comment directly above `func (l *Live) UpdatePR`, starting with `UpdatePR`, e.g. `// UpdatePR applies the non-nil title and body in u to pull request n, and logs the outcome.` Reason: clears the docs finding.
Comment-only; no code changes. Check the comments match the behaviour of `l.w.UpdateLabel` / `l.w.UpdatePR` before wording.

### Network inputs
None.

### Test plan
- No new tests; behaviour is unchanged.
- Run `make lint test` (per CLAUDE.md); `go build ./internal/effects/` must pass.
- Check `go doc ./internal/effects Live.UpdateLabel` and `Live.UpdatePR` show the new text.

### Risk
Low: comments only, no public interface or protected path touched.

### Size
S: one file, `internal/effects/live.go`, about 2 changed lines.
