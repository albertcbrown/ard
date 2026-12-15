# Plan for #1153

## Implementation

### Steps
1. In `internal/agent/transcript/transcript_test.go`, add `TestNewBuilderMatchesBuild` (new). It reuses the imports already there (`agent`, `time`, `testing`) and needs no new ones. The test:
   - builds three `Entry` values with `agent.KindText` lines, where the second has a `Time` (as in `TestKimiInheritsTime`);
   - calls `b := NewBuilder(Options{})` by name;
   - feeds each entry through `b.Add(e)` and appends the returned blocks;
   - compares the result with `Build(es, Options{})`, using `reflect.DeepEqual` (add the `reflect` import) or by comparing `Render` output;
   - asserts the first block has `Gap == false` and the second has `Gap == true`, which shows the builder keeps state between `Add` calls.
   Reason: the scanner finding is that no test names `NewBuilder`.
2. Add a second small case in the same test, or a subtest. It checks that two Builders made by `NewBuilder` do not share state: the second builder's first block has `Gap == false`.
3. Run `make lint test`. No production code changes.

### Network inputs
None.

### Test plan
- `TestNewBuilderMatchesBuild`, in `internal/agent/transcript/transcript_test.go`.
  - Input: three text entries, one with a timestamp.
  - Expected: incremental `Add` output equals `Build` output; the first block has no gap and the later ones do; the stamps match those in `TestKimiInheritsTime`.
- Independent builders: a fresh `NewBuilder` starts with no gap.
- Edge case: an entry with no lines returns no blocks.
- Command: `go test ./internal/agent/transcript/`, then `make lint test`.
- Scanner check: `go test -coverpkg=./... ./...` still runs the `NewBuilder` statement, and a test now calls it by name.

### Risk
Low. This is a test-only change, with no public interface, protected path, migration, security or concurrency impact.

### Size
S (about 30 changed lines). File touched: `internal/agent/transcript/transcript_test.go`.
