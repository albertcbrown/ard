---
role: lead
status: done
attempt: 1
next: [triage:engineer]
worker: engineer
---
The lint scanner reported one staticcheck SA1011 finding in a test file of the ui package. A string literal in that test contains a byte that is not valid UTF-8. The fix is local to the test and changes no user-visible behaviour, so only the engineer needs to plan it.

## Routing
- triage:engineer: pick a rewrite that keeps the test's intent and passes staticcheck, such as a byte-level check or a split of the check. Confirm that make lint test passes.
- worker engineer: small test-only change in internal/ui.

## Open issues
None.
