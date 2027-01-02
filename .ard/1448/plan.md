# Plan for #1448

## Implementation

### Steps
1. In `internal/triage/tests.go`, directly above `func (e *TestsError) Error() string` (line 34), add a doc comment starting with the method name, for example: `// Error returns the fixed message "tests section: <Msg> (line <Line>)". It carries the line number only, never text from the plan.` No code changes; the comment documents the exported method so the docs scanner stops reporting it.
2. Run `make lint test`.

### Network inputs
None.

### Test plan
No new tests, because only a comment changes. Run `make lint test` (the repository's command per CLAUDE.md) and check that it passes. The docs scanner finding `docs:undoc:internal/triage:TestsError.Error` should no longer be reported. Edge case: the comment must begin with `Error ` to satisfy Go doc convention.

### Risk
Low. It is a comment-only change. It touches no protected paths, public behaviour, migrations or security-sensitive code.

### Size
S (about 2 changed lines). Files touched: `internal/triage/tests.go`.
