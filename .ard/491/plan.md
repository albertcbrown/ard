# Plan for #491

## Implementation

### Steps
1. In `internal/costblock/costblock.go` (line 21), add a doc comment directly above the `const (` block that holds `Begin`, `End`, `MaxBlockBytes` and `MaxBodyRunes`. Start it with the name `Begin`, for example: `// Begin and End are the markers that open and close the cost block in an issue body; MaxBlockBytes and MaxBodyRunes are its size limits.` A comment on a const block documents every name in it, so this clears the finding. Leave the existing per-constant comments as they are. Do not change any code.

### Network inputs
None.

### Test plan
- Run `make lint test`. Expected result: it passes with no behaviour change.
- Run `go doc ./internal/costblock Begin`. Expected result: it shows the new comment.
- Edge case: confirm `gofmt` leaves the file unchanged (`make fmt`).

### Risk
Low. This is a comment-only change. It touches no protected paths, public interface, migration, security-sensitive code or concurrency.

### Size
S (about 3 changed lines). File touched: `internal/costblock/costblock.go`.
