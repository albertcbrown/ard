---
role: lead
status: done
attempt: 1
next: [triage:engineer]
worker: engineer
---
The lint scanner reported unchecked error returns in the local executor package: test helpers in two test files, plus Close and Kill calls in the Unix process code. These are narrow fixes inside one package with no change to behaviour or interfaces, so only the engineer needs to plan them.

## Routing
- triage:engineer: decide per call site whether to handle, return, or explicitly discard each error (for example, best-effort Close and Kill on cleanup paths), and confirm that `make lint test` passes.
- worker engineer: small code change in internal/executor/local and its tests.

## Open issues
- In proc_unix.go, the Kill and Close calls look like best-effort cleanup. The fix should keep that behaviour, not turn cleanup failures into new errors.
- Sibling lint issues 932 and 933 cover other packages and do not overlap with this one.
