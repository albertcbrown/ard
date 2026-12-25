---
role: engineer
status: done
attempt: 1
---
Adds tests for the lazyGate methods Ready, Summarize and MissedCount in internal/servecmd, which the coverage scan reported as never run. Test-only; no production change.

## Changes
- internal/servecmd/limitsnotify_test.go: TestLazyGateOpen (not limited and limited at 95%), TestLazyGateMissedCount (0, then 2 after two Missed calls), TestLazyGateBookUnavailable (closed store: Ready errors, Summarize false, MissedCount 0, failed open not cached).

## Testing
Ran `go test ./internal/servecmd/` and `go vet` on the package; both pass. gofmt reports nothing. I did not run `make lint test`.

## Open issues
None.
