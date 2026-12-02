# Plan for #541

## Implementation

### Steps
1. `internal/intake/intake.go`, directly above the `const (` that declares `OutcomeSkip`, `OutcomeAdmit` and `OutcomeRefuse` (about line 45): add a block comment beginning with the first name, e.g. `// OutcomeSkip, OutcomeAdmit and OutcomeRefuse are the values of Outcome: skip takes no action this poll, admit lets the issue enter triage, refuse means the label is present but not honoured.` Reason: a comment on a const block documents every name in it.
2. Same file, above the `const (` that declares `ReasonAllMode` through `ReasonBadConfig` (about line 53): add `// ReasonAllMode and the other Reason constants are the stable reason strings Admit returns, used in slog events and the refusal comment.` Keep it to comments only; do not rename or reorder constants.
3. Run `gofmt -l internal/intake` and `make lint test`. If the scanner still flags a block, make the comment start with the exact name it reports (OutcomeAdmit / ReasonAllMode is the reported name, but the first constant in each block is OutcomeSkip / ReasonAllMode); in that case begin the Outcome comment with "OutcomeSkip".

### Network inputs
None.

### Test plan
- No new tests: comment-only change, no behaviour change.
- Run `make lint test`; the existing tests in `internal/intake` must still pass.
- Check with `go doc ./internal/intake` that both blocks show the comments.

### Risk
Low. Comments only; no protected paths, interfaces, migrations or concurrency touched.

### Size
S. File touched: `internal/intake/intake.go` (about 6 lines).
