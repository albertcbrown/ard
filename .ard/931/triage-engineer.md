---
role: engineer
status: done
attempt: 1
---
Fixes the unchecked error returns in the local executor package. Best-effort Kill and Close calls in proc_unix.go are discarded explicitly so behaviour stays the same, and the test files check their errors. Size S, risk low.

## Open issues
None.
