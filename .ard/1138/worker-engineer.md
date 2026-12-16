---
role: engineer
status: done
attempt: 1
---
Drops the redundant embedded `Globals` from a selector in the serve command, clearing the staticcheck QF1008 finding with no behaviour change.

## Changes
- internal/servecmd/serve.go: `e.Globals.LogLevel` becomes `e.LogLevel` in the `cli.NewLogger` call.

## Testing
Ran `go build ./...` and `go test ./internal/servecmd/`; both pass. I did not run `make lint`. No new tests, since behaviour is unchanged.

## Open issues
None.
