---
role: engineer
status: done
attempt: 1
---
Re-checked the plan against current main: the mirror poller re-reads blocked-by edges of open waiting issues every 5 minutes, off the triage tick, so the gate gains no GitHub call. It includes poller tests, a fake-based test and a proposal update. Size S to M, risk low.

## Open issues
- The slow-timer option was chosen over a gate-side live re-read; a maintainer who prefers the other should say so.
- The proposal sentence on blocked-by reads sits in one very long line (around line 617), so the edit should be a small targeted replacement.
