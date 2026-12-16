---
role: lead
status: done
attempt: 1
next: [triage:engineer]
worker: engineer
---
The missing-tests scanner found three functions in internal/controller that no test covers: OutcomeRecorder.SetQueue, Owners and hasStage. The fix only adds unit tests in that one package and changes no behaviour, so the engineer can plan it alone.

## Routing
- triage:engineer: name the test files and cases that call SetQueue and Owners by name and run hasStage, and give the test command.
- worker engineer: add the unit tests in internal/controller.

## Open issues
None.
