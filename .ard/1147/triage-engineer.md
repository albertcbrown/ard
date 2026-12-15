---
role: engineer
status: done
attempt: 1
---
Removes the redundant `time.Duration` type from one variable declaration in `internal/github/transport.go`, which clears the staticcheck ST1023 finding. The plan has one step and relies on the existing tests plus `make lint test`. Size S, risk low.

## Open issues
None.
