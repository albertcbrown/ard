---
role: engineer
status: done
attempt: 1
---
Fixes the four unchecked error returns in internal/closeout. The two deferred Close calls are wrapped to discard the error explicitly, and the two test setup calls now fail the test on error. Size S, risk low.

## Open issues
None.
