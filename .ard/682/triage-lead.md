---
role: lead
status: done
attempt: 1
next: [triage:engineer]
worker: engineer
---
The missing-tests scanner reported three exported functions in the internal scanner package that no test calls by name. The fix is test-only work inside that one package, so only the engineer needs to plan it.

## Routing
- triage:engineer: plan unit tests that name and run Unavailable.Scan, InlineCode and Snapshot.Sorted, and the test command.
- worker engineer: add the tests in internal/scanner with no production code change.

## Open issues
None.
