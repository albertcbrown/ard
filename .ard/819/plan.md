# Plan for #819

## Implementation

### Steps
1. Edit `internal/effects/effects_test.go`, `TestLiveForwarding`: add the table row `{"AddBlockedBy", "AddBlockedBy3 5", func(l *Live) error { return l.AddBlockedBy(ctx, 3, 5) }}` after the `PinIssue` row. The existing loop then checks the writer call (the `recorder` type joins its args with fmt.Sprint, so `3` and `5` get a space between them) and that a writer error is wrapped with "effects: " and still matches `github.ErrNotFound`. This covers `Live.AddBlockedBy` by name.
2. In the same file, in the "synthetic numbers rejected" subtest, add `l.AddBlockedBy(ctx, n, 5)` and `l.AddBlockedBy(ctx, 3, n)` to the `errs` list so both `bad` checks run (n = -1 and 0) and the recorder sees no call.
3. Optional, to cover the logging: in the same file add `TestLiveAddBlockedByLogs`. It uses `jsonLog()`, `NewLive(&recorder{}, gitx.New(""), lg)` and `AddBlockedBy(ctx, 3, 5)`. It then asserts the log buffer holds `"op":"AddBlockedBy"`, `"target":3` and `"blocker":5`. No production code changes.

### Network inputs
None.

### Test plan
- `TestLiveForwarding/AddBlockedBy`: (3, 5) gives the writer call "AddBlockedBy3 5". With the writer failing with `github.ErrNotFound`, the error wraps it and contains "effects: ". File: `internal/effects/effects_test.go`.
- `TestLiveForwarding/synthetic numbers rejected`: n in {-1, 0} as either argument gives `ErrSyntheticTarget` and no writer call.
- `TestLiveAddBlockedByLogs`: the log record has op, target and blocker.
- Command: `go test ./internal/effects/...`, then `make lint test`. Check coverage with `go test -coverpkg=./... ./internal/effects/ -run TestLive`.

### Risk
Low. Test-only change; no protected paths, public interfaces, migrations or concurrency touched.

### Size
S. Files touched: `internal/effects/effects_test.go`.
