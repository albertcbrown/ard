# Plan for #679

## Implementation

### Steps
1. `internal/prwatch/watch_test.go`: extend `TestLoopBasics` (or add `TestTickTimeout`) to call `(*Loop).TickTimeout(nil)` and `TickTimeout(&config.Resolved{})` on `New(Deps{})` and expect `5 * time.Minute`. Covers `Loop.TickTimeout` (`loop.go:107`).
2. `internal/prwatch/watch_test.go`: new `TestAppIDCaches`. Use `newHarness(t, false)`, `h.gh.SetAppID("ci", 42)`, `h.rd.reset()`. Call `h.loop.appID(ctx, "ci")` twice: both return 42, nil. Check the underlying fake read happens once if observable (otherwise change the registered id with `SetAppID("ci", 43)` after the first call and assert the second call still returns 42). Then call `appID(ctx, "missing")`, expect an error satisfying `errors.Is(err, github.ErrNotFound)`, and a later `SetAppID("missing", 9)` is then found (errors are not cached). Covers all `Loop.appID` paths (`loop.go:224`).
3. `internal/prwatch/watch_test.go`: new `TestLogOnce`. Build `tick` values directly: `&tick{l: New(Deps{}), log: slog.New(slog.NewTextHandler(&buf, nil))}` with a `bytes.Buffer`. Non-dry (`dry: false`): two calls with the same key give two log lines. Dry (`dry: true`): two calls with the same key give one line, and a different key gives another. Covers `tick.logOnce` (`loop.go:197`). Optionally also add a dry-run harness test that ticks twice over a human-merged PR and counts `prwatch.would_record_human_merge` lines, to cover the caller at `watch.go:282`.

No production code changes. New imports in the test file as needed: `bytes`, `errors`, `log/slog`.

### Network inputs
None.

### Test plan
Command: `go test ./internal/prwatch/ -cover`, then `make lint test`.
- TestLoopBasics/TickTimeout: nil and empty config -> 5m (`watch_test.go`).
- TestAppIDCaches: hit after first read returns the cached 42; unknown slug returns ErrNotFound; failure is not cached.
- TestLogOnce: non-dry repeats; dry dedupes per key; distinct keys both log.
Edge/failure cases: the not-found error path, and the dry-run dedupe across two ticks.

### Risk
Low. Test-only change in one package, with no protected paths, interfaces, migrations or security code. `tick.logOnce` and `appID` take a mutex, so run with `-race` once.

### Size
S. Files: `internal/prwatch/watch_test.go` (about 60 lines added).
