# Plan for #1446

## Implementation

### Steps
1. `internal/operator/feed_test.go` (append; no production change): add new test `TestFeedFailLogsOnceAndRedacts`. Add a new helper type `failStore` that embeds `Store` (the existing interface) and overrides `MaxEventID(ctx) (int64, error)` to return an error built from a configurable message (new field `err error`). Use a unique name so it does not clash with helpers added by #1431 or #1438.
2. In the test, build `f := r.feed(func(o *Options){ o.Store = &failStore{Store: r.store, err: errors.New("db down " + planted)} })`, and call `f.Tick(ctx)` twice. `Tick` calls `open`, which fails on `MaxEventID`, so `Feed.fail("open", err)` runs (`internal/operator/feed.go:148`).
3. Add subtests: (a) redaction: the log output contains `operator.feed_error` and `[REDACTED]`, not `planted`; (b) dedupe: after two Ticks there is exactly one `feed_error` line for op=open; (c) withheld: error text containing "FLAGME" (rule flagged) and "BOOM" (clean error) logs `(withheld)`; (d) nil `Clean` logs the raw message; (e) recovery: clear `err`, Tick again, then fail it again, and a second warning appears (covers `ok("open")` resetting the dedupe).

### Network inputs
None.

### Test plan
- Cases as listed in step 3, all in `internal/operator/feed_test.go`, using `newRig`, `testClean` and `syncBuf` (r.logs).
- Run: `go test ./internal/operator/ -run TestFeedFail -count=1`, then `make lint test`.
- Coverage check: `go test -coverpkg=./... ./internal/operator/` shows `Feed.fail` above 0%.
- Failure case: if #1438 lands first and changes `fail` to take a context argument, adjust only the call path; the test drives `Tick`, so it does not call `fail` directly and is unaffected.

### Risk
Low. Test-only, one package, no protected paths, no public interface, no concurrency changes. The only risk is a merge conflict in `feed_test.go` with #1438 and #1431.

### Size
S. Files: `internal/operator/feed_test.go`.
