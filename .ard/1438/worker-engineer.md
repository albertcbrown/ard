---
role: engineer
status: done
attempt: 1
---
Stops the operator feed from logging a feed error when the only cause is its own context ending at shutdown. Real store errors with a live context still log once per op.

## Changes
- internal/operator/feed.go: `fail` now takes the context and returns quietly (no log, no failing mark) when the context is done and the error is `context.Canceled` or `context.DeadlineExceeded`; all call sites pass `ctx`.
- internal/operator/feed_test.go: a `blockStore` fake and tests for cancel during SetMeta, Events and open (no `feed_error`), a live-context store error logging once per op (cursor, poll), and the edge cases (a cancel error with a live context logs; a non-cancel error with a done context logs).

## Testing
- `go test -race ./internal/operator/` passes; `go vet` and gofmt clean.
- `go test -race -count=20 -run TestStartOperatorFeed ./internal/servecmd/` passes.
## Open issues
- The 200-run race loop and `make lint test` were not run here (time limit); only the 20-run loop and package tests.
