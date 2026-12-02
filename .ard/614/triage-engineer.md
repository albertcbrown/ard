---
role: engineer
status: done
attempt: 1
---
Adds unit tests in internal/github/auth_test.go that call AppAuth.DiscoverInstallation, DefaultAPIBaseURL and IsTransientToken by name, using the existing fake HTTP stub. No production code changes; size S, risk low.

## Open issues
None.
