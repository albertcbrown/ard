# Plan for #874

## Implementation

### Steps
All edits are in `internal/executor/kube/`. Control flow does not change; best-effort cleanup is logged or explicitly discarded, and test setup errors fail the test.

1. `result.go`, `writeDone`: replace the three `os.Remove(tmp)` calls (lines 52, 59, 62) with `_ = os.Remove(tmp)`. The first removes a stale temp file that may not exist; the other two are cleanup after an error that is already being returned or after the link succeeded. Use `defer func() { _ = os.Remove(tmp) }()` for the deferred one.
2. `watch.go`, `step`: `e.revoke(ctx, lj)` (lines 102, 110, 115, 136, 142, 149) returns an error from `Tokens.RevokeToken`. Add a new helper `func (e *Executor) revokeLogged(ctx context.Context, h executor.Handle, lj *liveJob)` that calls `e.revoke` and, on error, does `e.o.Log.Warn("kube.revoke_failed", "job", h.JobID, "err", err)` (same style as `kube.stdout_copy_failed`). Replace the six calls with it. Revocation is best-effort and must not change the job's end reason.
3. `watch.go`, `pull`: 
   - line 181 and the two later `os.RemoveAll(res)` calls (203, 209): `_ = os.RemoveAll(res)` (best-effort; the directory is recreated or abandoned).
   - line 195: `defer func() { _ = resp.Body.Close() }()` (read-only body).
   - line 197: `_, _ = io.Copy(io.Discard, io.LimitReader(resp.Body, 4096))` (draining for connection reuse).
4. `watch.go`, `copyRegular` (line 256): `defer func() { _ = in.Close() }()`; the file is read-only. The `out.Close()` error is already joined.
5. `roleimage.go`:
   - line 145: `fmt.Fprintf(h, ...)` to a `hash.Hash` never fails: `_, _ = fmt.Fprintf(h, "base %s\n", base)`, with a short comment. The `h.Write` below is not flagged.
   - lines 262, 268, 271, 280 `resp.Body.Close()`: `_ = resp.Body.Close()` (the body is already read or unused).
   - lines 354-355, in the deferred cleanup of `runBuilder`: capture the errors and log them with `e.o.Log.Warn("kube.builder_cleanup_failed", "pod", name, "err", err)`, skipping `api.ErrNotFound`. Check first that `e.o.Log` is non-nil in the role-image tests; if it may be nil, use `_ =` instead. The doc comment says it "always removes the pod and Secret", so a leaked builder deserves a log line.
   - line 442 `defer rc.Close()`: `defer func() { _ = rc.Close() }()`.
6. `roleimage_test.go`:
   - `finish` (lines 139, 141): check the errors from `SetContainer` and `SetPhase` and report them with `e.t.Errorf(...)`. `finish` runs inside goroutines started by `builds`, so use `Errorf`, not `Fatalf`. Confirm the field name of the `*testing.T` on `env`; if there is none, add one in `newEnv`.
   - line 81 `w.Write(...)` in the registry handler: `_, _ = w.Write(...)`.
   - lines 444, 445, 449: wrap in `if err := ...; err != nil { t.Fatal(err) }`.
7. Run `make fmt`, then `make lint test`, or `go test ./internal/executor/kube/...` and `golangci-lint run ./internal/executor/kube/...`. All 15 findings should be gone.

### Network inputs
None.

### Test plan
- Existing tests, `go test ./internal/executor/kube/...`: the whole package must still pass (they cover `step`, `pull`, `writeDone` and `runBuilder`).
- New test, `watch_test.go`, named `TestStepRevokeFailureStillEnds`: a fake `Tokens` whose `RevokeToken` returns an error, and a pod that is gone. Expected: `step` still ends the job as `EndEvicted`, and a `kube.revoke_failed` warning is logged. Reuse the existing Tokens fake and log capture in the package's tests, if there are any.
- Edge cases: `revoke` called a second time (it returns nil because `tokenGone` is set, so no extra log); an `ErrNotFound` on cleanup in `runBuilder` is not logged.
- Failure case: a `SetPhase` error in the `finish` helper fails the test.

### Risk
Low. There is no change in behaviour except for the added warning logs. It touches no protected path, public interface, migration or concurrency logic. `revoke` is security-adjacent (token revocation), but errors there are only logged, as before.

### Size
S, under about 80 changed lines. Files: `internal/executor/kube/result.go`, `watch.go`, `roleimage.go`, `roleimage_test.go`, and optionally `watch_test.go`.
