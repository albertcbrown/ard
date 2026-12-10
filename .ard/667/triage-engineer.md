---
role: engineer
status: done
attempt: 1
---
Records the real timer deadline and a backoff flag per loop in the scheduler, carries them through the snapshot, and replaces the next-tick lines in the UI with countdowns. The plan has five steps with fake-clock tests for countdown, wake reset and backoff. Size M, risk low.

## Open issues
- I did not confirm that the housekeeping loops run through the same scheduler runner as the other loops. The worker should check this and cover them if they do not.
- The snapshot may not yet carry per-loop running and paused state. The worker should add it if it is missing.
