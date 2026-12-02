---
role: engineer
status: done
attempt: 1
---
Adds unit tests for the two unexported helpers in internal/github: the context-aware sleep (non-positive, timer fires, cancelled context) and the nil-safe string helper. Test-only change in one package, size S, risk low.

## Open issues
None.
