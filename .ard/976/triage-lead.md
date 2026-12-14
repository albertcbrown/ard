---
role: lead
status: done
attempt: 1
next: [triage:engineer]
worker: engineer
---
The lint scanner found unchecked error returns in one package, internal/gitx. There are deferred and direct Close calls in local.go and snapshot.go, plus setup calls and Close calls in two test files. This is a narrow fix inside one package with no change to behaviour or interfaces, so only the engineer needs to plan it.

## Routing
- triage:engineer: choose how each Close error is handled. Options are to join it into the named return error, to discard it explicitly on cleanup paths, or to call t.Fatal in tests. The engineer also confirms that make lint test runs clean for the package.
- worker engineer: small code change in internal/gitx and its tests.

## Open issues
- Sibling lint issues 977 (internal/initcmd) and 978 (internal/jobexec) cover other packages and do not overlap with this one.
