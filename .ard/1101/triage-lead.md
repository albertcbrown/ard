---
role: lead
status: done
attempt: 1
next: [triage:engineer]
worker: engineer
---
The lint scanner flagged a single nolint directive on a deferred transaction rollback in the SQLite migration code. The fix is local to one function: handle or explicitly discard the rollback error so the directive can go, with no change to behaviour or interfaces.

## Routing
- triage:engineer: pick how to handle the deferred rollback error (for example ignore the expected "already committed" error explicitly) and confirm the lint and test run.
- worker engineer: small code change in one file with the existing tests.

## Open issues
- Issue 1100 covers the same pattern in the sibling scannerdb package. The two could share one approach, but neither depends on the other.
