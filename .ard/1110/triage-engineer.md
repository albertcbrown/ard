---
role: engineer
status: done
attempt: 1
---
Refreshes the plan to the narrowed scope: the triage interval default moves from 15m to 1m, and a `loop.overrun` watchdog in the scheduler is shown as `overrun` in the command center, with docs and tests. Size M, risk low.

## Open issues
- The 1m default raises GitHub read volume until the mirror-only tick follow-ups land.
- The defaults comment in `.ard/config.yaml` already says 1m, so no human edit is needed.
- The goroutine dump via signal is out of scope: SIGUSR1 is already used for wake, so it needs a different signal and its own issue.
