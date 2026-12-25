---
role: engineer
status: done
attempt: 1
---
Adds table-driven tests in the existing internal/agentjob/nudge_test.go that call NudgeMessage and ResumeCommand directly, covering the success path and the credential and agent errors. No production code changes. Size S, risk low.

## Open issues
None.
