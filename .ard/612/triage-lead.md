---
role: lead
status: done
attempt: 1
next: [triage:engineer]
worker: engineer
---
The lint scanner flagged two SA4000 findings in a test in internal/servecmd/reaping_test.go. The test calls a memoized accessor twice in one comparison to check that the instance is shared. The fix only touches the test: store each call's result in its own variable before comparing, so that staticcheck stops flagging it and the sharing check still works. Production code does not change, so only the engineer needs to plan it.

## Routing
- triage:engineer: rewrite the shared-instance comparisons in TestSharedParts (lines 58 and 61) so they keep their meaning, then confirm that `make lint test` passes.
- worker engineer: a small edit to one test file.

## Open issues
None.
