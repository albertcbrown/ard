---
role: engineer
status: done
attempt: 1
---
Adds a test that calls `NewBuilder` by name, which closes the missing-tests finding. No production code changes.

## Changes
- internal/agent/transcript/transcript_test.go: new `TestNewBuilderMatchesBuild` (and the `reflect` import). It checks that incremental `Add` output equals `Build`, that gaps appear from the second block on, that a fresh builder shares no state, and that an empty entry yields no blocks.

## Testing
Ran `go test ./internal/agent/transcript/`: pass. gofmt reports nothing. `make lint test` was not run.

## Open issues
None.
