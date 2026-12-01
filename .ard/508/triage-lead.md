---
role: lead
status: done
attempt: 1
next: [triage:engineer]
worker: engineer
---
The docs scanner found three exported methods on the Kubernetes API fake that have no doc comments. The fix only adds comments to one file in an internal test package. Behaviour does not change, so the engineer can plan and implement it alone.

## Routing
- triage:engineer: list the three methods to document and the lint and test run that confirms the fix.
- worker engineer: add the doc comments in the fake package.

## Open issues
None.
