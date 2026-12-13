---
role: lead
status: done
attempt: 1
next: [triage:engineer]
worker: engineer
---
The lint scanner found 20 unchecked error returns in one package, the Kubernetes executor (internal/executor/kube), mostly in its tests. It is a narrow cleanup with no change to user-visible behaviour, public interfaces or stored data, so only the engineer needs to plan it.

## Routing
- triage:engineer: for each finding, decide whether to handle the error, fail the test, or explicitly discard it, and set the test run (make lint test).
- worker engineer: edit code and tests in internal/executor/kube.

## Open issues
- In kube.go, the unchecked DeletePod, RevokeToken and Discard calls are best-effort cleanup that runs on a context that cannot be cancelled. The plan should say whether to log those errors or to discard them explicitly. Either way the cleanup path's behaviour must not change.
- In logs.go and result.go, the unchecked Close and WriteString calls on files are on write paths. Checking them could surface errors that are silently ignored today, so the plan should say how to treat them.
