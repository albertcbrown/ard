# Plan for #501

## Implementation

### Steps
1. `internal/effects/live.go`, above `func (l *Live) PinIssue` (line 83): add a comment starting "PinIssue pins issue n through the GitHub writer and logs the effect. It rejects an invalid issue number before any call." Reason: missing doc comment.
2. `internal/effects/live.go`, above `func (l *Live) RemoveLabel` (line 97): add a comment starting "RemoveLabel removes label from issue n through the GitHub writer and logs the effect. It rejects an invalid issue number before any call."
3. `internal/effects/live.go`, above `func (l *Live) Push` (line 180): add a comment starting "Push pushes op.Ref to op.Remote through the git client and logs the effect, including whether force-with-lease was used." Match the style of the existing comments in the file.

No behaviour change; comments only.

### Network inputs
None.

### Test plan
- No new tests: comments only. Run `make lint test` (the repository's command) and confirm it passes.
- Check that the docs scanner no longer reports the three findings.
- Failure case: a comment not starting with the method name would still be flagged by lint or the scanner, so begin each with the name.

### Risk
Low. Comments only; no protected paths, interfaces, migrations or concurrency touched.

### Size
S. Files touched: `internal/effects/live.go` (about 6 lines added).
