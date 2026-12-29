---
role: lead
status: done
attempt: 1
next: [triage:engineer]
worker: engineer
---
The lint scanner found one unchecked error return in a test helper call in the internal/deps package tests. The fix is narrow and test-only, so it needs only the engineer's plan and the engineer worker.

## Routing
- triage:engineer: confirm the flagged call site and how the test should handle the error, plus the lint and test run.
- worker engineer: one-line test fix, verified with make lint test.

## Open issues
- Open issue #1318 lists the internal/deps package in its plan. The overlap is small because this fix only touches one line of deps_test.go, but whichever change merges second may need a rebase.
