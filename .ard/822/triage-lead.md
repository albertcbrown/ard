---
role: lead
status: done
attempt: 1
next: [triage:engineer]
worker: engineer
---
A missing-tests scanner finding: two exported functions in the internal/state package, Store.RecentJobs and ValidModel, have no test that names them. Adding unit tests is a narrow, test-only change, so only the engineer needs to plan it.

## Routing
- triage:engineer: name the test files and the cases that call both functions by name, and the test run.
- worker engineer: add the unit tests in internal/state.

## Open issues
- Open issue #821 covers other missing-tests findings in the same package, and its plan names internal/state/usage_test.go and internal/state/store_test.go. Tests for ValidModel (usage.go) would likely land in the same files, so the two pull requests may conflict. The engineer should place the new tests so they don't collide, or a maintainer can sequence the two.
