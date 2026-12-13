---
role: engineer
status: done
attempt: 1
---
Makes every unchecked error return in internal/executor/local explicit: the few in docker.go and local.go stay best-effort with a discard and a comment, and test setup calls now fail the test on error. Size M, risk low.

## Open issues
None.
