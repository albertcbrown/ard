# Plan for #1353

## Implementation

### Steps
1. In `internal/servecmd/mirror_test.go`, add `TestMirrorLoopNoBackoff` (new). Build the loop with `mirrorLoop(&wiring{mirror: mirror.New(nil), Reader: fake.New()})` as `TestMirrorLoopIdentityAndFloor` does, assert it implements `controller.NoBackoffer` (`internal/controller/loop.go:62`) and that `NoBackoff()` returns true. This runs `mirrorTicker.NoBackoff` (`mirror.go:136`) and pins the retry-every-interval behaviour. No production code changes; imports are already present.

### Network inputs
None.

### Test plan
- `TestMirrorLoopNoBackoff` in `internal/servecmd/mirror_test.go`: input is the mirror loop; expected is the `NoBackoffer` assertion succeeds and `NoBackoff()` is true; failure case is the loop not implementing the interface.
- Run `go test ./internal/servecmd -run TestMirrorLoop`, then `make lint test`.

### Risk
Low. Test only; no protected paths, interfaces, migrations or concurrency touched.

### Size
S. Files: `internal/servecmd/mirror_test.go`.
