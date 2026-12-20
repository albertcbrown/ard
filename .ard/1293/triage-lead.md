---
role: lead
status: done
attempt: 1
next: [triage:engineer]
worker: engineer
---
The missing-tests scanner reports that two exported functions in internal/starterdrift, CheckSnapshot and ParseLock, are never named by a test. The fix only adds tests inside that one package and changes no behaviour, so only the engineer is needed.

## Routing
- triage:engineer: name the test cases for ParseLock (lock.go) and CheckSnapshot (origin.go), and say which test files they go in (drift_test.go and origin_test.go already exist).
- worker engineer: add the unit tests and run make lint test.

## Open issues
None.
