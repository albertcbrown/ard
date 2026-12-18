---
role: engineer
status: done
attempt: 1
---
Adds tests that call RenderPause, RenderResume and RenderNoSignal by name, closing the missing-tests findings for the notify package. No production code changed.

## Changes
- internal/limits/notify/notify_test.go: TestRenderPause (reset time, unknown reset, hostile window), TestRenderResume (seven-day, hostile window), TestRenderNoSignal; imports timefmt so the expected reset time is zone-independent.

## Testing
Ran `go test ./internal/limits/notify/`: passes. gofmt reports no issues. I did not run `make lint test`.

## Open issues
- The full `make lint test` was not run.
