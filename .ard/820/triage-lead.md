---
role: lead
status: done
attempt: 1
next: [triage:engineer]
worker: engineer
---
The missing-tests scanner reports that the merger loop's one-line TickTimeout method in internal/merger/loop.go runs in no test. The fix is a small unit test in the merger package, like the existing one for the reviewer loop, so only the engineer needs to plan it.

## Routing
- triage:engineer: name the test file and assertions (the 5-minute value for nil and empty config), and the test command.
- worker engineer: add the unit test. No production code changes.

## Open issues
None.
