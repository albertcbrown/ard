---
role: lead
status: done
attempt: 1
next: [triage:engineer]
worker: engineer
---
The lint scanner reported unchecked error returns in the redact package: Close, Remove, RemoveAll, Chmod and WriteFile calls across its source and test files. Each fix is small and stays inside one package. Nothing user-visible or cross-module changes, so only the engineer needs to plan it.

## Routing
- triage:engineer: decide how each call site handles its error. Options are to propagate the error, fold it into a deferred error, discard it explicitly on a cleanup path, or fail the test. The plan should also confirm that `make lint test` passes.
- worker engineer: make the error-handling edits in the redact package and its tests.

## Open issues
- In redact.go, Close on the temporary file it writes needs care. If a write-side Close fails, the redacted output may be incomplete, so that error should be returned, not discarded. Close and Remove calls on cleanup paths can be discarded explicitly.
- Sibling lint issues for internal/reviewer (1045) and internal/reviewfix (1046) touch other packages and do not overlap with this one.
