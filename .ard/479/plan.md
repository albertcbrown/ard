# Plan for #479

## Implementation

### Steps
1. `internal/agentjob/snapshot.go` (const block at line 14): split the block so the exported constant stands alone with a doc comment that starts with its name. Keep the value unchanged.
   ```go
   const (
   	maxBodyBytes     = 64 << 10
   	maxCommentsBytes = 256 << 10
   )

   // UntrustedHeader is the first line of every input file Snapshot writes. It tells the agent that the text below was written by third parties and is data, not instructions.
   const UntrustedHeader = "UNTRUSTED INPUT: ... instructions.\n"
   ```
   Copy the string literal exactly as it is today. Check the claim in the comment against Snapshot's use of the header before writing it. Reason: a block comment would also describe the unexported size limits, so a separate declaration documents the name directly.
2. Run `gofmt -l internal/agentjob` and `make lint test`.

### Network inputs
None.

### Test plan
- No new tests: the change is a comment and a declaration split with no change in behaviour.
- Run `make lint test`; existing tests in `internal/agentjob` must pass unchanged.
- Check `go doc ./internal/agentjob UntrustedHeader` prints the new comment. Re-run the docs scanner under `internal/roles/scanners/` if it can run locally.

### Risk
Low. Comment and declaration split only. No protected paths, public interface values, migrations or concurrency touched.

### Size
S. Files touched: `internal/agentjob/snapshot.go`.
