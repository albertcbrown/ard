---
role: engineer
status: done
attempt: 1
---
Fixes the eight errcheck findings in internal/jobpre. Deferred closes and the temp-file removal are discarded explicitly, `os.Setenv` errors are returned, and test setup calls fail the test. Size S, risk low.

## Open issues
None.
