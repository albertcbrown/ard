---
role: engineer
status: done
attempt: 1
---
Fixes the 20 unchecked error returns in the Kubernetes executor package. Best-effort cleanup calls are logged as warnings with behaviour unchanged, test calls fail the test on error, and the log file and result directory closes are handled explicitly. Size S to M, risk low.

## Open issues
- Decision made in the plan: cleanup errors in kube.go and logs.go are logged, not propagated. The only behaviour change is that the directory sync in result.go can now return a close error. A maintainer can veto that.
- The optional new test needs error injection in the fake client; the worker should skip it if the fake does not support it.
