---
role: lead
status: done
attempt: 1
next: [triage:engineer]
worker: engineer
---
A docs scanner finding: two exported methods on Conversion in internal/setupcmd/convert.go have no doc comments. The fix is adding Go doc comments in one file and changes no behaviour, so it needs only the engineer's plan.

## Routing
- triage:engineer: list the two doc comments to add and confirm the lint and test run.
- worker engineer: add the doc comments to internal/setupcmd/convert.go.

## Open issues
None.
