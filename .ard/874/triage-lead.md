---
role: lead
status: done
attempt: 1
next: [triage:engineer]
worker: engineer
---
The lint scanner reported unchecked error returns from errcheck in one package, the Kubernetes executor (result.go, roleimage.go, watch.go and roleimage_test.go). The fix is narrow and internal: handle, log or explicitly discard each error, and fail tests on setup errors. So only the engineer needs to plan it.

## Routing
- triage:engineer: decide, call by call, whether to propagate, log or explicitly discard the error (cleanup calls such as DeletePod, DeleteSecret, revoke, Close and RemoveAll), and set the lint and test run.
- worker engineer: small code and test change in one package.

## Open issues
- Some calls are best-effort cleanup on error paths. Where the intended behaviour is to ignore the error, the plan should discard it explicitly rather than change control flow.
