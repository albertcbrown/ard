---
role: engineer
status: done
attempt: 1
---
Adds a fixed docs/site ignore to overlap detection, a new delete-link write through the effect layer, and a re-check that reverses or drops ard-set overlap and migration links when an issue is approved. The plan has ten steps with table-driven tests on the GitHub fake. Size L, risk medium because it adds a method to the public writer interface and deletes links.

## Open issues
- The issue puts the re-check in the approvals watch, but that loop is mirror-only and makes no GitHub calls. The plan runs it from the triage gate, which the approval already wakes. A maintainer should confirm.
- GitHub's writer has no remove-link call yet, so the plan adds `DeleteBlockedBy` (the fake already has a differently shaped `RemoveBlockedBy` test helper).
- A fixed docs/site ignore was chosen over a configurable list, to avoid a new config key.
- The optional gate_wait log line is included as a small, droppable step.
