---
role: lead
status: done
attempt: 1
next: [triage:engineer]
worker: engineer
---
The docs scanner found one exported method with no doc comment: the Error method of TestsError in internal/triage/tests.go. The fix is a single doc comment with no change in behaviour, so only the engineer needs to plan it.

## Routing
- triage:engineer: name the one comment to add and the check to run (make lint test).
- worker engineer: add the doc comment in internal/triage/tests.go.

## Open issues
None. No other open ard issue names internal/triage/tests.go.
