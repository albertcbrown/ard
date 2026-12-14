---
role: lead
status: done
attempt: 1
next: [triage:engineer]
worker: engineer
---
The lint scanner reported four unchecked error returns in one package, internal/closeout: two deferred Close calls in fetched.go and two setup calls in fetched_test.go. This is a narrow, local fix with no change in behaviour or interface, so only the engineer needs to plan it.

## Routing
- triage:engineer: decide how to handle each unchecked error (for example, fail the test on setup errors and handle or deliberately discard the deferred Close errors) and confirm that make lint test passes.
- worker engineer: small code and test change confined to internal/closeout.

## Open issues
None.
