---
role: lead
status: done
attempt: 1
next: [triage:engineer]
worker: engineer
---
The missing-tests scanner found one unexported helper in the internal/ui log filter that no test runs. The fix is a test-only change in a single package with no change in behaviour, so only the engineer needs to plan it.

## Routing
- triage:engineer: choose the test file and the cases that exercise the helper in internal/ui/logfilter.go, and plan the test run.
- worker engineer: add the unit tests.

## Open issues
- Open lint issue #1285 also touches internal/ui, but its plan names ctllog.go rather than logfilter.go, so the two should not conflict.
