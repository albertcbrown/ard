---
role: engineer
status: done
attempt: 1
---
Fixes the two unchecked Close errors in internal/committer: an explicit discard on the read-only file in request.go, and a t.Cleanup that reports the error in the dry-run test. Size S, risk low.

## Open issues
None.
