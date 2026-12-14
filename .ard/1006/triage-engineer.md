---
role: engineer
status: done
attempt: 1
---
Handles every unchecked error return in internal/jobpost. The two production Close calls are discarded on purpose, and the tests check their file and chmod errors and fail on them. Size S, risk low.

## Open issues
None.
