---
role: lead
status: done
attempt: 1
next: [triage:engineer]
worker: engineer
---
The docs scanner reported three exported methods in internal/scanner that have no doc comments. The fix is to add Go doc comments in two files with no change in behaviour, so only the engineer planner and the engineer worker are needed.

## Routing
- triage:engineer: confirm the three declarations and write the comment-only steps, with `make lint test` as the check.
- worker engineer: add doc comments to DecodeError.Error and DecodeErrors.Error in internal/scanner/finding.go, and to Loop.Claims in internal/scanner/loop.go.

## Open issues
None.
