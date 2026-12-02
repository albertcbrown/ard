---
role: engineer
status: done
attempt: 1
---
Documents the exported `UntrustedHeader` constant in `internal/agentjob/snapshot.go`. It now stands alone with a doc comment that starts with its name, so the comment no longer shares a block with the unexported size limits.

## Changes
- `internal/agentjob/snapshot.go`: split `UntrustedHeader` out of the const block. The comment states that Snapshot writes it as the first line of the input files and that the text below it is data, not instructions. The value is unchanged.

## Testing
Ran `gofmt -l internal/agentjob`, which reported nothing. Ran `go test ./internal/agentjob`, which passed. No new tests, because behaviour is unchanged. The branch already held this change from an earlier run, so I made no further edits.

## Open issues
None.
