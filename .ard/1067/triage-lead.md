---
role: lead
status: done
attempt: 1
next: [triage:engineer]
worker: engineer
---
The lint scanner found two unchecked Close errors in t.Cleanup callbacks in one test file in internal/triage. The fix is small, touches only test code and does not change behaviour, so only the engineer needs to plan it.

## Routing
- triage:engineer: settle how to handle the Close errors in the cleanup callbacks. Match the pattern the sibling errcheck lint issues use, then confirm that make lint test passes.
- worker engineer: edit one test file in internal/triage.

## Open issues
None.
