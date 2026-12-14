---
role: lead
status: done
attempt: 1
next: [triage:engineer]
worker: engineer
---
The lint scanner reported eight unchecked error returns from errcheck in internal/jobpre, in pre.go and pre_test.go. This is a narrow lint fix inside one package with no change to behaviour or public API, so only the engineer needs to plan it.

## Routing
- triage:engineer: decide for each site whether to handle, return or explicitly discard the error (deferred Close and Remove calls, os.Setenv, and test setup calls that should fail the test), and confirm that make lint test passes.
- worker engineer: small code change in internal/jobpre with lint and test verification.

## Open issues
- Sibling lint issues for internal/jobpost (#1006) and internal/github/fake (#1005) are open. They touch different files and do not block this one, but the three fixes should handle the errors the same way.
