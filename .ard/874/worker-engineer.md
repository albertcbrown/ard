---
role: engineer
status: done
attempt: 1
---
Clears the 15 errcheck findings in the Kubernetes executor package without changing control flow: best-effort cleanup is discarded explicitly or logged, and test setup errors now fail the test.

## Changes
- result.go: `os.Remove(tmp)` calls in `writeDone` discard the error explicitly.
- watch.go: new `revokeLogged` helper wraps `revoke` and logs `kube.revoke_failed` as a warning; the six call sites in `step` use it. `os.RemoveAll`, `Body.Close`, `io.Copy` and `in.Close` discard errors explicitly.
- roleimage.go: builder pod/Secret cleanup logs failures (`kube.builder_cleanup_failed`), skipping not-found; hash `Fprintf`, `resp.Body.Close` and `rc.Close` discard errors explicitly.
- roleimage_test.go: `finish` reports `SetContainer`/`SetPhase` errors with `t.Errorf`; `MkdirAll`/`WriteFile` failures call `t.Fatal`; the handler's `w.Write` discards its result.

## Testing
`go test ./internal/executor/kube/` passes. `golangci-lint run ./internal/executor/kube/...` no longer reports any of the issue's 15 findings.

## Open issues
- The plan's `TestStepRevokeFailureStillEnds` was not added: the package's `tokens` test fake always returns nil from `RevokeToken`, so it would need a fake change. The new helper is small and logging-only.
- Lint still reports other errcheck findings in the package (for example `logs.go`, `result.go:74` `f.Close`, `kube_test.go`) that are not in this issue; they are likely covered by the near-duplicate issue.
