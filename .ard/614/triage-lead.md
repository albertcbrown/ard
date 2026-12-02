---
role: lead
status: done
attempt: 1
next: [triage:engineer]
worker: engineer
---
The missing-tests scanner found three exported functions in internal/github/auth.go that no test calls by name. The fix is to add unit tests in that one package. Production code and user-visible behaviour stay the same, so only the engineer needs to plan it.

## Routing
- triage:engineer: plan tests for AppAuth.DiscoverInstallation, DefaultAPIBaseURL and IsTransientToken, using a fake HTTP server where the code calls the API, and set the test run.
- worker engineer: add the unit tests in internal/github and run make lint test.

## Open issues
None.
