---
role: lead
status: done
attempt: 1
next: [triage:engineer]
worker: engineer
---
The lint scanner reported two unchecked Close errors in test cleanup functions in one test file of the reviewfix package. The fix is narrow and only touches tests, so only the engineer needs to plan it.

## Routing
- triage:engineer: settle how to handle the Close errors in the test cleanups, and confirm that make lint test passes.
- worker engineer: small edit to one test file.

## Open issues
None.
