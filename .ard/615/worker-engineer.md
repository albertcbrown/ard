---
role: engineer
status: done
attempt: 1
---
Adds unit tests for the two unexported helpers in internal/github that no test ran: the context-aware sleep and the nil-safe string helper. No production code changes.

## Changes
- internal/github/transport_test.go: TestSleepCtx (zero/negative duration with live and cancelled contexts, 1ms timer, positive duration with cancelled context) and TestSleepCtxCancelDuringWait (cancel mid-sleep, guarded by a timeout).
- internal/github/convert_test.go (new): TestStr for nil, empty and non-empty pointers.

## Testing
Ran `go test ./internal/github/` (pass), `go vet ./internal/github/` (clean) and gofmt (clean).

## Open issues
- `make lint test` timed out after 2 minutes in this environment, so the full suite was not run.
