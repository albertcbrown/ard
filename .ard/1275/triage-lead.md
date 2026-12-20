---
role: lead
status: done
attempt: 1
next: [triage:engineer]
worker: engineer
---
The lint scanner found one unchecked error in a test cleanup in the reaper package's sweep test. It is a one-line, test-only fix, so it needs only the engineer's plan and the engineer worker.

## Routing
- triage:engineer: choose how the cleanup should handle the error (report it through the test, or discard it on purpose) and confirm that `make lint test` passes.
- worker engineer: one-line change in internal/reaper/sweep_test.go.

## Open issues
- Issue #1276 (unused findings in internal/reaper) touches the same package. The two changes should not conflict, but they may land close together.
