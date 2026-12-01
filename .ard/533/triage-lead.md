---
role: lead
status: done
attempt: 1
next: [triage:engineer]
worker: engineer
---
The docs scanner found three exported methods on the test fake in internal/github/fake that have no doc comments. The fix adds Go doc comments to that one file and changes no behaviour, so only the engineer needs to plan it.

## Routing
- triage:engineer: list the three methods in internal/github/fake/fake.go and the checks to run (make lint test).
- worker engineer: add doc comments that start with each method's name, in the style of the existing comments in the file.

## Open issues
- Other exported methods in the same file, such as ListCheckRuns, ListCommitStatuses, AppID and GetApp, also look undocumented but are not in this issue. They probably belong to other docs-scanner groups. The worker should change only the three methods listed here.
