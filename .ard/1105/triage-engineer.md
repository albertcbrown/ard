---
role: engineer
status: done
attempt: 1
---
Rewrites three negated compound conditions in internal/redact (two source files and one test) with De Morgan's law to clear the staticcheck QF1001 findings, without changing behaviour. Size S, risk low, though the package is security-sensitive so the existing tests must pass unchanged.

## Open issues
None.
