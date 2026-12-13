---
role: engineer
status: done
attempt: 1
---
Handles the 15 unchecked-error findings in the Kubernetes executor package: best-effort cleanup is explicitly discarded or logged, and test setup errors now fail the test. The plan has seven steps and one new test for the revoke path. Size S, risk low.

## Open issues
- Issue 873 has a near-identical title (errcheck in the same package). The two may overlap on the same files, so merge conflicts are possible. A maintainer may want to confirm the scopes.
- Whether `e.o.Log` is always non-nil in the role-image tests, and the field name of the test's `*testing.T` on the test `env`, are for the worker to confirm.
