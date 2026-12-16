---
role: lead
status: done
attempt: 1
next: [triage:engineer]
worker: engineer
---
A scanner found three functions in the executor workspace package that the tests never call or run. The fix is to add unit tests inside that one package with no change to production behaviour, so only the engineer needs to plan it.

## Routing
- triage:engineer: plan tests that call the read-only chmod helper and the home-directory setup by name, and that run the default sidecar URL helper, using the package's existing test files.
- worker engineer: add the unit tests in internal/executor/workspace.

## Open issues
None.
