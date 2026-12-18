# Plan for #1151

## Implementation

### Steps
1. `internal/mirror/mirror_test.go`: add `TestDrop`. Build `m := New(nil)`, `m.Apply([]github.Issue{issue(1, github.StateOpen, t0), issue(2, github.StateOpen, t0)}, t0)` (signature `Apply(items []github.Issue, now time.Time)`, as in `TestReplaceDropsAbsent`), call `m.Drop(1)`, and check that `m.Get(1)` reports not found, `m.Get(2)` still exists and `m.Open()` holds only #2. Also call `m.Drop(99)` (absent) and check it does not panic and leaves the mirror unchanged. This covers all three statements of `Mirror.Drop` (mirror.go:266).
2. `internal/mirror/stale_test.go`: add `TestStaleAfter`, table-driven: 30s gives 90s, 10s gives 30s, 0 gives 0. It calls `StaleAfter` by name. The existing `TestStaleness` only reaches it through `Check`.
3. `internal/mirror/stale_test.go`: add `TestStalenessLastPoll`. Use `m := New(nil)` and `s := NewStaleness(m, t0, func() time.Time { return t0 })`. Cases: no poll marked gives `t0` (the start time); `m.MarkPoll(t0.Add(-time.Hour))` (before start) gives `t0`; `m.MarkPoll(t0.Add(time.Minute))` gives `t0.Add(time.Minute)`. Compare with `Equal`. This covers all four statements of `Staleness.LastPoll` (stale.go:49).
4. Run `go test -race ./internal/mirror/` and `go test -coverpkg=./... -coverprofile=/tmp/c.out ./internal/mirror/`, then `go tool cover -func=/tmp/c.out | grep -E 'Drop|LastPoll|StaleAfter'`. Expect 100% for each. Finish with `make lint test`.

No production code changes. All edits are to existing test files in package `mirror`, using the existing `t0` and `issue` helpers.

### Network inputs
None.

### Test plan
- `TestDrop` (mirror_test.go): present item removed, others kept, absent number is a no-op.
- `TestStaleAfter` (stale_test.go): 30s gives 90s, 10s gives 30s, 0 gives 0.
- `TestStalenessLastPoll` (stale_test.go): the three cases above.
- Command: `make test`, or `go test -race ./internal/mirror/`.
- Edge cases: Drop on an absent number, a poll earlier than the start time, a zero interval.
- Failure cases: none beyond failing assertions.

### Risk
Low. The change is test only and touches no protected paths or public interfaces. Open issue #1110 also plans edits to `internal/mirror/mirror.go`. That would only matter if it changed `Drop` semantics, and then these tests would need small edits.

### Size
S (about 50 changed lines). Files: `internal/mirror/mirror_test.go`, `internal/mirror/stale_test.go`.
