---
role: lead
status: done
attempt: 1
next: [triage:engineer]
worker: engineer
---
The missing-tests scanner reports that the exported constructor NewBuilder in internal/agent/transcript runs only indirectly through Build and is never called by name in a test. The fix adds a test in the existing transcript_test.go that calls NewBuilder directly. It touches one package and changes no behaviour, so only the engineer needs to plan it.

## Routing
- triage:engineer: plan a test in internal/agent/transcript/transcript_test.go that calls NewBuilder and feeds entries through Add, and confirm the test command.
- worker engineer: add the test-only change and run make lint test.

## Open issues
None.
