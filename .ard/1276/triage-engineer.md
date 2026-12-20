---
role: engineer
status: done
attempt: 1
---
Removes the unused `now` field from the `sweepExec` test helper in the reaper package. No code reads or sets it. Size S, risk low.

## Open issues
- Issue #1275 may touch other test files in the same package. The two changes are independent, but they could conflict if worked on at the same time.
