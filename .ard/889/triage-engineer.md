---
role: engineer
status: done
attempt: 1
---
Makes the triage gate remove a stale `ard:pending` label when the lead is already done, so following the regate comment now ends in a worker start with no manual cleanup, and logs the skip or wait reason at info for approved issues. Size S, risk low.

## Open issues
- The plan picks a gate-side variant of the first proposed option (the lead claim and the close-out code stay as they are). A maintainer should confirm that choice when approving, since it changes a label rule documented in docs/proposal.md.
- Edits to docs/proposal.md may conflict with open issues #881 to #884, in different sections.
