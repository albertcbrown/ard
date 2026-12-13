# Plan for #873

## Implementation

### Steps
All edits are in `internal/executor/kube/`. Each step builds on its own.
1. `kube.go` (~l.204, 218, `Discard` on error paths): replace the bare call with `if derr := e.o.WS.Discard(context.WithoutCancel(ctx), h); derr != nil { e.o.Log.Warn("kube.discard_failed", "job", j.ID, "err", derr) }`. The returned error stays the original one. Best-effort cleanup is logged, not propagated. Use the job id variable already in scope.
2. `kube.go` (~l.272, `revoke` closure): call `RevokeToken`, and on error log `e.o.Log.Warn("kube.revoke_failed", "job", h.JobID, "err", err)`. The closure still returns nothing, so its callers are unchanged.
3. `kube.go` (~l.289): same pattern for `DeletePod` with `kube.pod_delete_failed`. Control flow and the returned `create secret` error are unchanged.
4. `logs.go` (l.25): replace `defer f.Close()` with `defer func() { if cerr := f.Close(); cerr != nil { e.o.Log.Warn("kube.log_close_failed", "job", h.JobID, "err", cerr) } }()`.
5. `logs.go` (l.44): `if _, werr := f.WriteString(rest + "\n"); werr != nil { log Warn "kube.log_write_failed" once per call; continue }`. Behaviour is unchanged: logs stay best-effort and the follower does not abort.
6. `logs.go` (l.46): `_ = rc.Close()`. Closing a read-only response body has no useful error. Add a short comment.
7. `result.go` (l.74, `syncDir`): the file is opened read-only for Sync. Use a named return `(err error)` and `defer func() { if cerr := f.Close(); err == nil { err = cerr } }()`. This is small, keeps the existing error contract and surfaces a close failure.
8. `helpers_test.go`: check `e.fake.SetPodIP` (l.227) with `if err := ...; err != nil { e.t.Fatal(err) }`. In `tarGz`, check `io.WriteString`, `tw.Close` and `gz.Close` with `t.Fatal`. `tarGz` already takes `t`.
9. `kube_test.go`: in HTTP handlers (l.75, 142, 148, 154, 160, 172, 342) change `w.Write(x)` to `_, _ = w.Write(x)`, since a handler write failure is not testable here. Check `e.fake.CreatePod`, `DeletePod`, `Evict`, `Mutate`, `SetContainer`, `SetInitContainer` and `SetPhase` (l.183-219) and `e.ex.Cleanup` (l.499) with `t.Fatal` or `e.t.Fatal`. In the table funcs `func(e *env, h executor.Handle)`, use `e.t.Fatal(err)`. In the l.183-184 goroutine or closure, use `t.Error` if it is not on the test goroutine. If `Mutate` has no error return, read its signature first. The linter says it does.
10. Run `make lint test`. Confirm no remaining errcheck findings in the package.

### Network inputs
None.

### Test plan
- Existing suite `go test ./internal/executor/kube/...` (via `make test`) must pass unchanged. It covers the cleanup paths: create-secret failure, the Encode failure discard, log follow and result pull.
- New, optional case in `kube_test.go`: `TestStart_CleanupErrorsLogged`. The fake client's `DeletePod` returns an error while `CreateSecret` fails. Expected: Start returns the `create secret` error and the log buffer contains `kube.pod_delete_failed`. Add it only if the fake supports error injection.
- Edge: `followLogs` write failure must not stop the follow loop; the behaviour is unchanged.
- `make lint` must report zero errcheck findings in `internal/executor/kube`.

### Risk
Low. Production changes are logging on best-effort cleanup paths plus a `syncDir` close error. No public interface, migration or protected path is touched, and there is no concurrency change. The one behavioural change is that `syncDir` can now return a close error.

### Size
S to M (about 60-90 changed lines). Files: `internal/executor/kube/kube.go`, `logs.go`, `result.go`, `helpers_test.go`, `kube_test.go`.
