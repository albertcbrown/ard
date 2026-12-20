---
role: lead
status: done
attempt: 1
next: [triage:engineer]
worker: engineer
---
A missing-tests scanner finding: one exported function in the PR gate package has no test that calls it by name. The fix is a test-only change inside one package, with no change in behaviour, so only the engineer needs to plan it.

## Routing
- triage:engineer: list the cases to test for ResolveApps in internal/prgate/checks.go, alongside the existing checks_test.go.
- worker engineer: add the unit tests and run make lint test.

## Open issues
None.
