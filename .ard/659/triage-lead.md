---
role: lead
status: done
attempt: 1
next: [triage:engineer]
worker: engineer
---
This fixes a flaky lock test. The child helper in the controller tests drops the lock it acquires, so garbage collection can release the flock while the child is still running. The change touches only one test file and does not affect behaviour or any interface, so only the engineer needs to plan it.

## Routing
- triage:engineer: plan how to keep the helper's lock reachable without sleeps, and how to verify it with a repeated run, including under aggressive GC.
- worker engineer: small edit to the test helper in internal/controller/lock_unix_test.go.

## Open issues
None.
