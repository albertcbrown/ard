---
role: lead
status: done
attempt: 1
next: [triage:engineer]
worker: engineer
---
The lint scanner found unchecked error returns in one test file of the fake Kubernetes API package. The fix stays inside that test file: check the errors (or fail the test on them) and close the reader properly. Production code and behaviour do not change.

## Routing
- triage:engineer: list each flagged call site and how to handle its error in the test, and confirm that `make lint test` passes.
- worker engineer: small test-only edit in internal/executor/kube/api/fake/fake_test.go.

## Open issues
None.
