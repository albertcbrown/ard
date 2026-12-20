---
role: lead
status: done
attempt: 1
next: [triage:engineer]
worker: engineer
---
This is a docs-only fix that brings the operations page in line with the code: which loops run while paused, the missing Reaper causes, the janitor, and short descriptions of the stale, reviewfix and prwatch loops. It touches one file and changes no code, so the engineer plan is the only triage needed.

## Routing
- triage:engineer: check each claim against the cited code, then write the edit steps for docs/site/operations.md and the docs-check run.
- worker engineer: edit the docs page and confirm that make docs-check passes.

## Open issues
- Overlap with other open docs issues: #1258 owns the costs/disk loop names and #1253 owns the status-issue sentence, so this change should leave both alone. #1261 edits other docs pages but not this one, so the two should not conflict.
