# Plan for #615

## Implementation

### Steps
1. In `internal/github/transport_test.go` (existing, package `github`), add table-driven `TestSleepCtx` for `sleepCtx(ctx, d) error` (`internal/github/transport.go:67`): no production change. Cases listed in the test plan.
2. Create `internal/github/convert_test.go` (new, package `github`) with `TestStr` for `str(p *string) string` (`internal/github/convert.go:9`).
3. Run `go test ./internal/github/` then `make lint test`.

### Network inputs
None.

### Test plan
Command: `go test ./internal/github/ -run 'TestSleepCtx|TestStr'`, then `make lint test`.
- TestSleepCtx (transport_test.go):
  - zero duration, live ctx: expect nil.
  - negative duration, live ctx: expect nil.
  - non-positive duration, cancelled ctx: expect `context.Canceled`.
  - 1ms timer, live ctx: expect nil.
  - long duration (1h), ctx cancelled after a short delay: returns `context.Canceled` promptly (guard with a timeout so the test fails rather than hangs).
  - already-cancelled ctx with a positive duration: expect `context.Canceled`.
- TestStr (convert_test.go): nil returns ""; pointer to "" returns ""; pointer to "x" returns "x".
- Avoid real long sleeps; keep durations at a few ms.

### Risk
Low. Test-only, one package, no protected paths, public interfaces or concurrency changes in production code.

### Size
S. Files: `internal/github/transport_test.go`, `internal/github/convert_test.go` (new).
