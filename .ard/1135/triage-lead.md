---
role: lead
status: done
attempt: 1
next: [triage:engineer]
worker: engineer
---
The lint scanner found one staticcheck QF1008 finding in a merger package test file: a selector names an embedded field that can be left out. The fix is a one-line change in a test, so only the engineer needs to plan it.

## Routing
- triage:engineer: confirm the selector change and that `make lint test` passes.
- worker engineer: one-line test-code change in internal/merger/loop_test.go.

## Open issues
None.
