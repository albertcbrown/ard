---
role: lead
status: done
attempt: 1
next: [triage:engineer]
worker: engineer
---
The missing-tests scanner found two exported functions in internal/agentjob/nudge.go, NudgeMessage and ResumeCommand, that no test calls by name. The fix only adds unit tests in that package's existing nudge_test.go and changes no behaviour, so the engineer alone plans it.

## Routing
- triage:engineer: write the test cases for both functions and the test run.
- worker engineer: add the tests in internal/agentjob.

## Open issues
None. This change only adds tests, and no open ard issue touches internal/agentjob.
