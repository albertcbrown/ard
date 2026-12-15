---
role: lead
status: done
attempt: 1
next: [triage:engineer]
worker: engineer
---
The lint scanner found unchecked error returns in the tarball package, in two source files and two test files. The fix stays inside one package and changes no interface or user-visible behaviour, so only the engineer needs to plan it.

## Routing
- triage:engineer: decide for each finding how to handle the error, and name the lint and test run that proves the fix.
- worker engineer: error-handling fixes in the tarball package and its tests.

## Open issues
- The deferred and explicit Close calls on files written during unpack can hide write errors. The engineer should return those errors, not just silence them for the linter.
- No other open issue names files in this package, so the fix should not collide with the other lint issues.
