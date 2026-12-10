# Plan for #659

## Implementation

### Steps
1. `internal/controller/lock_unix_test.go`: add a package-level `var helperLock *Leader` (new) with a comment saying it keeps the helper's lock reachable so the finalizer on its `*os.File` cannot close the descriptor and drop the flock.
2. Same file, `TestMain` helper branch (lines 17-24): replace `if _, err := AcquireLeader(p); err != nil {` with `l, err := AcquireLeader(p); if err != nil {`, then assign `helperLock = l` before writing "ok\n". Keep `select {}`. Optionally add `runtime.KeepAlive(helperLock)` after it is not needed, since a package-level variable is always reachable. No sleeps.

### Network inputs
None.

### Test plan
- Existing `TestLockDiesWithProcess` (`internal/controller/lock_unix_test.go`): while the child lives, the parent `AcquireLeader` returns `ErrLeaderHeld`; after kill, acquisition succeeds.
- Run `go test ./internal/controller/ -run TestLockDiesWithProcess -count=200` and the same with `GOGC=1`; both must pass.
- Then `make lint test`.

### Risk
Low. Test-only change; no public interface, protected path, migration or concurrency change.

### Size
S. Files: `internal/controller/lock_unix_test.go` (about 5 changed lines).
