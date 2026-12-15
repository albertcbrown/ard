---
role: lead
status: done
attempt: 1
next: [triage:engineer]
worker: engineer
---
The lint scanner flagged one staticcheck quick-fix (QF1002) in the configuration package's error formatting. The fix is a small local rewrite of a single switch statement with no change in behaviour, so only the engineer needs to plan it.

## Routing
- triage:engineer: confirm the switch rewrite in internal/config/errors.go keeps the output identical, and name the lint and test commands to run.
- worker engineer: a one-function refactor in internal/config, checked by the existing tests and a clean lint run.

## Open issues
- Issue #1104 also touches internal/config, in network_test.go, a different file, so the two changes should not conflict.
