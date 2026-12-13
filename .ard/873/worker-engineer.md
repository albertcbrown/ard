---
role: engineer
status: done
attempt: 1
---
Fixes every errcheck finding listed for internal/executor/kube. Best-effort cleanup failures are now logged instead of ignored, and tests check the errors they previously dropped.

## Changes
- kube.go: Discard, RevokeToken and DeletePod errors on cleanup paths are logged as warnings (kube.discard_failed, kube.revoke_failed, kube.pod_delete_failed). The returned errors are unchanged.
- logs.go: the log file close error is logged; a write error is logged once per call and the follower keeps going; the response body close is explicitly ignored with a comment.
- result.go: syncDir now returns a close error when Sync succeeded.
- helpers_test.go, kube_test.go: error returns are checked through a new env.must helper or t.Fatal; handler writes use `_, _ =`.

## Testing
Ran go vet and go test ./internal/executor/kube: pass. Ran golangci-lint on the package: none of the issue's findings remain. I did not add the optional TestStart_CleanupErrorsLogged case. I did not run the full make lint test.

## Open issues
- golangci-lint still reports other errcheck findings in this package that the issue does not list (watch.go os.RemoveAll and in.Close, result.go os.Remove at lines 52, 59 and 62, others), plus two staticcheck notes. I left them alone as out of scope.
