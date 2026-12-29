---
role: lead
status: done
attempt: 1
next: [triage:engineer]
worker: engineer
---
The missing-tests scanner reported that one one-line unexported method in the serve command's mirror ticker never runs in tests. The fix is a small unit test in that package with no behaviour change, so only the engineer plans it.

## Routing
- triage:engineer: name the test file and the assertion that runs the method, and the test command.
- worker engineer: add the unit test in internal/servecmd.

## Open issues
None.
