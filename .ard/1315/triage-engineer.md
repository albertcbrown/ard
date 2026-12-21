---
role: engineer
status: done
attempt: 1
---
Replaces the two unchecked database close calls in the scanner test cleanup with checked closes that fail the test on error. The plan has three steps and is test-only. Size S, risk low.

## Open issues
None.
