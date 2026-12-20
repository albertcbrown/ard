---
role: engineer
status: done
attempt: 1
---
Removes the unused `now` field from the `sweepExec` test helper in the reaper package. The plan was re-checked against main after the blocking issue closed. Nothing reads or sets the field, and the `time` import is still needed. Size S, risk low.

## Open issues
None.
