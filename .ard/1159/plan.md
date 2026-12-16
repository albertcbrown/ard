# Plan for #1159

## Implementation

### Steps
1. Edit `internal/deps/deps_test.go` (existing file, test-only; no production change). Add `TestIgnored`: a table-driven test calling `Ignored(p string) bool` by name, for the reason that the scanner needs a test naming it.
2. In the same file add `TestWouldCycle`: table-driven, calling `WouldCycle(ctx, blockers, pending, issue, blocker)` with a map-backed `BlockersOf` closure (`func(ctx, n) ([]int, error)`), no fake GitHub needed. This also covers the 2 statements not run today (the error return and the `maxWalk` cutoff).
3. Run `go test ./internal/deps/` then `make lint test`.

### Network inputs
None.

### Test plan
File: `internal/deps/deps_test.go`. Command: `go test ./internal/deps/ -run 'TestIgnored|TestWouldCycle' -v`, then `make lint test`.

`TestIgnored` (expect true): `.ard/1/plan.md`, `.ard-input/1/issue.md`, `docs/proposal.md`, `docs/layout.md`, `README.md`, `CLAUDE.md`, `AGENTS.md`, `go.mod`, `go.sum`. Expect false: `internal/deps/deps.go`, `docs/site/install.md`, `ard/x.go` (no match for the `.ard/` prefix), `sub/README.md` (exact match only), empty string.

`TestWouldCycle`:
- direct: blockers {2:[1]}, issue=1, blocker=2 -> true (2 already depends on 1).
- transitive: {3:[2], 2:[1]}, issue=1, blocker=3 -> true.
- none: {2:[3]}, issue=1, blocker=2 -> false.
- blocker equals issue -> true.
- pending edge closes the cycle: blockers empty, pending [{Issue:2,Blocker:1}], issue=1, blocker=2 -> true.
- pending edge unrelated -> false.
- diamond / revisit: shared node reached by two paths is visited once -> false, no hang.
- existing cycle among others (2<->3), issue=1, blocker=2 -> false (visited guard terminates).
- error: blockers returns an error for a node -> (false, err) with err matching via `errors.Is`.
- maxWalk: a chain of more than 50 nodes (n -> n+1) that ends at `issue` past the limit -> false, nil.

### Risk
Low. Test-only change in one file; no public interface, protected path, migration or concurrency change (`Apply`'s package mutex is not touched).

### Size
S (about 90 changed lines). Files touched: `internal/deps/deps_test.go`.
