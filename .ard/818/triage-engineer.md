---
role: engineer
status: done
attempt: 1
---
Fixes the eight unchecked error returns in internal/controller by discarding them explicitly where the error is irrelevant (best-effort lock metadata write, close after a failed flock, test cleanup) and keeping lock behaviour the same. Size S, risk low.

## Open issues
None.
