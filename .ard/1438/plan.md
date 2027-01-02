# Plan for #1438

## Implementation

### Steps
1. `internal/operator/feed.go`: change `func (f *Feed) fail(op string, err error)` to `fail(ctx context.Context, op string, err error)`. First line: `if ctx.Err() != nil && (errors.Is(err, context.Canceled) || errors.Is(err, context.DeadlineExceeded)) { return }`. It returns before touching `f.failing`, so a shutdown cancel neither logs nor marks the op as failed. A live-context store error still logs once per op. Reason: one place covers every caller.
2. Same file: pass `ctx` at every call site: `Tick` (`open`), `drainMirror` (`append`), `pollRing` (`append`), `pollState` (`poll`, `append`, `cursor`), and `emit` (`rotate`, using `oe.err`). `emit` already takes `ctx`. `fail` still uses `context.Background()` for `Clean`; leave that as is.
3. `internal/operator/feed_test.go` (new tests; coordinate with #1431, which also names this file, so append the tests and add no shared helpers that clash): add a `blockStore` fake that embeds `Store`. Its `Events`, `MaxEventID` and `Meta` return canned values. Its `SetMeta` or `Events` blocks on `<-ctx.Done()` and returns `ctx.Err()`, or returns a configurable error. Reuse the existing `rig`, `newRig`, `syncBuf` and `testClean` helpers in that file (#1431 has closed, so no clash remains); pass the fake through `rig.feed(func(o *Options){ o.Store = fake })`. Add the tests in the Test plan.

### Network inputs
None.

### Test plan
Command: `go test -race ./internal/operator/ ./internal/servecmd/`, then `go test -race -count=200 -run TestStartOperatorFeed ./internal/servecmd/`, then `make lint test`.
- TestTickCancelDuringSetMetaNoFeedError (feed_test.go): the fake `SetMeta` blocks after the first event. Cancel the context during `Tick`. Expected: the log has no `operator.feed_error`.
- TestTickCancelDuringEventsNoFeedError: the fake `Events` blocks until cancel. Expected: no `feed_error`.
- TestTickCancelDuringOpenNoFeedError: the fake `MaxEventID` or `Meta` returns `ctx.Err()` with the context already canceled. Expected: no `feed_error`.
- TestTickStoreErrorLiveContextLogsOnce: `SetMeta` returns `errors.New("boom")` with a live context, and `Tick` runs twice. Expected: exactly one `feed_error` with `op=cursor`. The same test for `Events` gives `op=poll`.
- Edge: a `context.Canceled` error while the context is live (for example, an error from an unrelated sub-context) still logs. An error other than cancellation, returned after the context is canceled, also still logs.

### Risk
Low. Error-reporting only, inside one internal package. No protected paths, public interfaces, migrations or security-sensitive code. The error text is still cleaned before logging. Concurrency is unchanged: `failedMu` is only skipped on the early return.

### Size
M (about 40 lines of code plus about 100 of tests). Files: internal/operator/feed.go, internal/operator/feed_test.go.
