---
role: engineer
status: done
attempt: 1
---
Adds a unit test that calls `Loop.TickTimeout` in the merger package, so the scanner's finding about it being never run by tests is addressed.

## Changes
- `internal/merger/loop_test.go`: new `TestLoopTickTimeout` asserting a 5 minute timeout for a nil and an empty `config.Resolved`.

## Testing
Ran `go test ./internal/merger/ -run TestLoopTickTimeout`: passes. `gofmt -l` reports nothing. I did not run the full coverage command.

## Open issues
None.
