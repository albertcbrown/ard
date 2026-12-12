---
role: lead
status: done
attempt: 1
next: [triage:engineer]
worker: engineer
---
The missing-tests scanner found that no test runs `Live.AddBlockedBy` in `internal/effects/live.go`. The fix is a narrow, test-only change in one package, so only the engineer needs to plan it.

## Routing
- triage:engineer: plan a unit test in `internal/effects` that covers the rejected-number paths and the call that is passed through to the writer and logged, following the existing test patterns in that package.
- worker engineer: add the test. No production code changes are expected.

## Open issues
None.
