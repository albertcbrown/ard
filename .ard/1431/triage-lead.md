---
role: lead
status: done
attempt: 1
next: [triage:engineer]
worker: engineer
---
The missing-tests scanner found three small functions in internal/operator that no test covers: NeedsHumanAdded in record.go, and the opError Error and Unwrap methods in writer.go. Fixing it only means adding tests in that package, with no change to behaviour, so the engineer is the only triage role needed.

## Routing
- triage:engineer: list the test cases. One test must call NeedsHumanAdded by name. Another must take an opError through the error path, for example with errors.Is or errors.As, so that Error and Unwrap both run.
- worker engineer: add the tests in internal/operator and check that make lint test passes.

## Open issues
None. No other open issue plans to change internal/operator.
