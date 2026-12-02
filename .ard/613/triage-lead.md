---
role: lead
status: done
attempt: 1
next: [triage:engineer]
worker: engineer
---
The lint scanner found one unchecked error return in a test cleanup in internal/budget/notice_test.go. The fix is a one-line change to that test file, so only the engineer needs to plan it.

## Routing
- triage:engineer: plan the one-line fix so the cleanup handles the error from closing the state store, matching how other tests in the repository do it, and confirm that make lint test passes.
- worker engineer: test-only change in one file.

## Open issues
None.
