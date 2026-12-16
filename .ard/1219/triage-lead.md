---
role: lead
status: done
attempt: 1
next: [triage:engineer]
worker: engineer
---
The lint scanner reported one unused test helper, the harness method that lists open issues in the scanner package's test harness. The fix is small and only touches tests: delete the helper, or use it in a test that needs it. Only the engineer needs to plan it.

## Routing
- triage:engineer: decide whether to delete the unused helper or use it in a test, and confirm that make lint test passes.
- worker engineer: test-only change in internal/scanner.

## Open issues
None.
