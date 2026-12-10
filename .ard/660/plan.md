# Plan for #660

## Implementation

### Steps
1. `internal/gitx/write.go`, `classifyPush` (line ~166): add a case after the ErrProtected case and before the transient case, or inside the transient case, that returns `ErrTransient` when the output contains the exact text `[remote rejected] (failed)`. The closing parenthesis makes the match exact, so `(failed to update ref)` keeps its existing handling and named reasons (`hook declined`, `protected branch hook declined`, `stale info`) are not matched. Implement it as a new unexported helper `bareRemoteFailed(out string) bool` (new) that checks each line for the suffix `[remote rejected] (failed)` after trimming whitespace, so it works with porcelain output (`!\tHEAD:refs/heads/x\t[remote rejected] (failed)`). Keep the ordering: stale, non-fast-forward and GH006 still win. Update the `classifyPush` doc comment.
2. `internal/gitx/gitx_test.go`, `TestClassifyPush`: add table cases (see test plan).
3. `make lint test`.

The close-out retry already acts on `ErrTransient` from `Push`, so no change is needed there. #534's close-out failure after its PR was open may have another cause; this plan covers only the `(failed)` classification.

### Network inputs
None.

### Test plan
File: `internal/gitx/gitx_test.go`, `TestClassifyPush`. Command: `go test ./internal/gitx/` and `make lint test`.
- "bare failed porcelain": `!\tHEAD:refs/heads/worker/engineer-548-x\t[remote rejected] (failed)` plus a `remote: Create a pull request for ...` line → ErrTransient (recorded output).
- "bare failed no tab": `! HEAD:refs/heads/x [remote rejected] (failed)` → ErrTransient.
- "failed with trailing reason stays": `[remote rejected] (failed to update ref)` → ErrTransient (existing).
- "named reason stays permanent": `[remote rejected] (hook declined)` → nil (existing); add `(failed hook)` or `(failed: denied)` → nil.
- "gh006 beats bare failed": GH006 line plus `(failed)` → ErrProtected.
- "stale beats bare failed": `! [rejected] (stale info)` plus `(failed)` → ErrStaleLease.
- Optionally one `Push`-level check is not needed; the classification is covered.

### Risk
Low. A small change in a classifier; the worst case is an extra retry of a permanent failure, which is bounded by close-out's existing retry. No protected paths, interfaces or migrations.

### Size
S. Files: `internal/gitx/write.go`, `internal/gitx/gitx_test.go`.
