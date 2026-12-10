---
role: lead
status: done
attempt: 1
next: [triage:engineer]
worker: engineer
---
The lint scanner found two unchecked Close errors in test files of the internal/closeout package. Each fix is a one-line change to a test, with no change to behaviour or public interfaces, so only the engineer needs to plan it.

## Routing
- triage:engineer: say how to handle each Close error in the two test files and confirm that `make lint test` passes.
- worker engineer: small test-only change in internal/closeout.

## Open issues
None.
