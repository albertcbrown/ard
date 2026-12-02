---
role: lead
status: done
attempt: 1
next: [triage:engineer]
worker: engineer
---
The docs scanner found three exported methods in internal/scanner with no doc comments: Loop.Name and Loop.Interval in loop.go, and ScanError.Error in store.go. The fix only adds Go doc comments in one package and does not change behaviour, so it needs only an engineer plan and the engineer worker.

## Routing
- triage:engineer: list the three comments to add and the lint and test run that checks them.
- worker engineer: add the doc comments. This is a comment-only change in internal/scanner.

## Open issues
- Loop.Claims, on the line next to Loop.Name in loop.go, has no doc comment either, but the scanner did not report it. The worker could document it in the same change.
