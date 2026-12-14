---
role: lead
status: done
attempt: 1
next: [triage:engineer]
worker: engineer
---
The lint scanner reported unchecked error returns (errcheck) in one package, internal/executor/local, mostly in its tests plus a few spots in docker.go and local.go. This is a narrow change inside one package with no new interface, so only the engineer needs to plan it before the engineer worker fixes it.

## Routing
- triage:engineer: decide for each finding whether to handle the error, fail the test, or discard it explicitly, and set the lint and test run that proves it.
- worker engineer: code change confined to internal/executor/local.

## Open issues
- The non-test findings in docker.go and local.go sit on executor paths (a best-effort container kill, log writes, deferred closes). The plan should keep their current best-effort behaviour rather than turn them into new failures.
- Issues 914 and 915 cover the same errcheck rule in other packages. They do not overlap with this one.
