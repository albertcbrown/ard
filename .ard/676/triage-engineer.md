---
role: engineer
status: done
attempt: 1
---
Fixes the three errcheck findings in internal/cli: the version command now returns its write error, the last-resort stderr writes in Run are explicitly discarded, and the test handler returns its write error. Size S, risk low.

## Open issues
None.
