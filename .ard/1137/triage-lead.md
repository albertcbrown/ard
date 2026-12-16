---
role: lead
status: done
attempt: 1
next: [triage:engineer]
worker: engineer
---
The lint scanner reported one low-severity staticcheck QF1008 finding in a test file of the stale scanner package. The fix is to drop the redundant embedded field from one selector. It changes no behaviour and no public interface, so only the engineer needs to plan it.

## Routing
- triage:engineer: confirm the one-line selector change in internal/scanner/stale/stale_test.go and that make lint test passes.
- worker engineer: make the test-only lint fix.

## Open issues
None. Several sibling lint issues are open for other packages, including QF1008 in internal/scanner. Each one covers different files, so none of them duplicates this issue.
