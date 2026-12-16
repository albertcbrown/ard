---
role: engineer
status: done
attempt: 1
---
Drops the redundant `time.Duration` type from the `serverBackoff` declaration, which clears the staticcheck ST1023 finding. Behaviour is unchanged because `time.Second` is already a `time.Duration`.

## Changes
- internal/github/transport.go: `serverBackoff := time.Second`.

## Testing
Ran `go test ./internal/github/`; it passes. No new tests, since behaviour is unchanged. I did not run `make lint`.

## Open issues
None.
