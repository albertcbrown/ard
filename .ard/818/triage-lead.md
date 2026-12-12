---
role: lead
status: done
attempt: 1
next: [triage:engineer]
worker: engineer
---
The lint scanner found eight places in internal/controller where an error return value is not checked. Most are in tests, and two are in the lock file code. The fix is narrow and stays inside one package with no change in behaviour, so only the engineer needs to plan it.

## Routing
- triage:engineer: decide for each call site whether to handle the error, report it in the test, or discard it explicitly. Then confirm that make lint test passes.
- worker engineer: small code change in internal/controller (lock_unix.go, lock_unix_test.go, status_test.go).

## Open issues
- In lock_unix.go, a failed write of the lock metadata or a failed close should either be returned or be discarded on purpose. Discarding it must not change how the lock is acquired.
- Issues 816 and 817 are sibling errcheck findings in other packages. Their files do not overlap with this one.
