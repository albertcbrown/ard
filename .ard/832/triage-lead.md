---
role: lead
status: done
attempt: 1
next: [triage:engineer]
worker: engineer
---
The lint scanner reported three unchecked Close error returns in the costs package's test file. The fix is confined to one test file with no behaviour or interface change, so only the engineer needs to plan it.

## Routing
- triage:engineer: list the three call sites and how to handle each Close error (for example, report it through the test), plus the lint and test run.
- worker engineer: small test-only change in internal/costs/costs_test.go.

## Open issues
None.
