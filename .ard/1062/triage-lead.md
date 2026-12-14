---
role: lead
status: done
attempt: 1
next: [triage:engineer]
worker: engineer
---
The lint scanner reported two unchecked error returns flagged by errcheck. Both are in test files of internal/snapshot. The fix is narrow, touches only test code and has no user-visible effect, so only the engineer needs to plan it.

## Routing
- triage:engineer: say how to handle each error (check it, report it through the test, or explicitly discard it) and note that the check is make lint test.
- worker engineer: small edit to two test files in internal/snapshot.

## Open issues
None.
