---
role: engineer
status: done
attempt: 1
---
Fixes the errcheck findings in the scannerdb package. Production code discards Close errors explicitly, where the real error is already returned or checked, and test cleanups either check the error or discard it on purpose. Size S, risk low.

## Open issues
None.
