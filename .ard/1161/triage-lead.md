---
role: lead
status: done
attempt: 1
next: [triage:engineer]
worker: engineer
---
The missing-tests scanner reports two small unexported helpers in the local executor package that no test runs: the Docker running-state check and a one-line byte reader wrapper. This is a narrow, test-only change (or removal of dead code) inside one package, so only the engineer needs to plan it.

## Routing
- triage:engineer: decide how to cover each helper, for example with a fake docker command for the running-state check, or whether the byte reader wrapper is unused and should be removed. Also write the test plan.
- worker engineer: add the unit tests, or remove the dead helper, in internal/executor/local.

## Open issues
- Issue #1160 covers the same package (internal/executor/local). Both plans may touch the same test files, so landing one before the other avoids merge conflicts.
