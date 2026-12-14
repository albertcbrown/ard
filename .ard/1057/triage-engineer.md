---
role: engineer
status: done
attempt: 1
---
Checks the unchecked error returns in seven test files of internal/roles, failing the test where a failure would hide a problem and discarding the error only in TestMain cleanup. Size S, risk low.

## Open issues
- Issue 1074 touches the same package; landing the two one after the other avoids merge conflicts.
