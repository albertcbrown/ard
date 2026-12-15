---
role: engineer
status: done
attempt: 1
---
Applies De Morgan's law to the hook-order check in `TestStartupHookOrder` so staticcheck QF1001 no longer fires. Behaviour is identical.

## Changes
- internal/servecmd/reaping_test.go: `!(resume < adopt && adopt < status)` became `resume >= adopt || adopt >= status`.

## Testing
Ran `go test ./internal/servecmd -run TestStartupHookOrder`: passes. The full package run timed out in this environment at 2 minutes, so it was not completed. `make lint` was not run.

## Open issues
- Full package tests and lint were not run here.
