---
role: lead
status: done
attempt: 1
next: [triage:engineer]
worker: engineer
---
A lint scanner reported one low-severity staticcheck ST1008 finding in a test helper in internal/configcmd/config_test.go, where a closure returns the error before two strings. The fix is a local reordering of that closure's return values and its call sites inside one test, with no change to production code, so only the engineer is needed.

## Routing
- triage:engineer: confirm the reordering of the helper's return values and its call sites, and the test and lint run.
- worker engineer: test-only code change in one file.

## Open issues
None.
