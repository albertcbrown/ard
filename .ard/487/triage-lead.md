---
role: lead
status: done
attempt: 1
next: [triage:engineer]
worker: engineer
---
The missing-tests scanner found one uncovered method: the error formatter on the Kubernetes API status error type in internal/executor/kube/api. The fix is a small unit test in that package, so it needs only the engineer's plan and the engineer worker.

## Routing
- triage:engineer: plan a test in the package's existing test file that calls the method and checks the formatted message.
- worker engineer: add the test-only change and run the configured lint and test targets.

## Open issues
None.
