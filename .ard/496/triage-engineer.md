---
role: engineer
status: done
attempt: 1
---
Adds Go doc comments to the three undocumented DryRun methods (UpdateIssue, UpdateIssueBody, UpdateLabel) in internal/effects/dryrun.go. The plan has five steps and no behaviour change. Size S, risk low.

## Open issues
- Other exported DryRun methods in the same file also lack comments. The plan leaves them for their own findings.
