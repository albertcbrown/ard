---
role: engineer
status: done
attempt: 1
---
Adds an injected wake callback to the triage gate so that, once per tick after it adds a worker label, it wakes the workers loop with a new reason `start`. The plan covers the servecmd wiring, a docs note and tests for start, hold, dry-run and nil-wake cases. Size S, risk low.

## Open issues
None.
