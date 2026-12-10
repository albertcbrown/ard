---
role: lead
status: done
attempt: 1
next: [triage:engineer]
worker: engineer
---
The lint scanner reported unchecked error returns from fmt print calls in three files of the internal/cli package (one test file and two command files). The fix is narrow and local to that package, so only the engineer plans it before the engineer worker makes the change.

## Routing
- triage:engineer: decide per call site whether to handle, return or explicitly discard the error (for example the version command and the run error path), and confirm `make lint test` passes.
- worker engineer: small code change in internal/cli with no change to user-visible output.

## Open issues
None.
