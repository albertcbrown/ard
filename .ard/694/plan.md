# Plan for #694

## Implementation

### Steps

1. `internal/committer/errors.go`: add `ErrMainMoved = fmt.Errorf("%w: main moved onto a requested path", ErrConflict)` (new). Wrapping `ErrConflict` keeps existing `errors.Is(err, ErrConflict)` callers working.
2. `internal/committer/merge.go`, `runMerge` (the `mainTip != s.mergeParent` check at line 48): replace the hard refusal with a recovery.
   - If `l.g.IsAncestor(ctx, RepoDir, s.mergeParent, mainTip)` is true (main only advanced), call `l.g.ChangedPaths(ctx, l.cfg.RepoDir, s.mergeParent, mainTip, declaredPaths...)` with the snapshot's declared paths (`s.declared`; check the exact type/shape and pass plain paths).
     - Nothing changed: the worker's files and main's new commits are disjoint, so "main's tree plus the declared files" is the correct merge. Carry on using `mainTip` (already used for the worktree and as second parent). Log one line naming both commits, e.g. `merge parent %.12s is behind main %.12s: re-merged the new tip, no declared path changed`.
     - Some changed: return `fmt.Errorf("%w: merge parent %.12s is behind %s (%.12s) and main changed %s; a new conflict round is needed", ErrMainMoved, ...)`. Never write the declared files over a newer main, as that would silently revert main's change.
   - If the parent is not an ancestor (or the ancestry check fails because the commit is unknown), keep `ErrMergeParent`, now with both commits and "not an ancestor of" in the text.
   - Update the `runMerge` doc comment ("There is no retry..."): main moving forward is now recovered; branch movement is still `ErrConflict`.
3. `internal/worker/run.go` (push error switch near line 721): add a case `errors.Is(err, committer.ErrMainMoved)` before `ErrConflict` with kind `"main moved"`. For it, call `jb.finishWithPR(ctx, s, "main changed files this branch also changes after the merge was prepared; a new conflict round is needed", closeout.Cause{})` instead of the generic `no_process` failure, so the job is not `executor:failed`. Check `internal/merger` and `internal/reviewfix` to confirm a needs-human PR with a computed conflict still gets a conflict round (`reviewfix.RequestRound`, reason `conflict`); if the hold label would block it, use the existing mechanism the merger uses for that case, not a new one.
4. Tests (see below). Update `TestCommitCodeMergeMainMovedAfterFetch`, which currently expects `ErrMergeParent` for a disjoint advance.

### Network inputs
None.

### Test plan
Command: `make lint test` (or `go test ./internal/committer/ ./internal/worker/`).
- `internal/committer/merge_test.go`
  - `TestCommitCodeMergeMainAdvancedClean` (rework of `...MainMovedAfterFetch`): main gets `c.txt` after the request's `MergeParent`; request with `own` file. Expect success, parents `[branchTip, newMainTip]`, tree has `c.txt`, `b.txt` and `new.go`.
  - `TestCommitCodeMergeMainAdvancedConflict`: main advances with a change to `new.go` (a declared path). Expect `errors.Is(err, ErrMainMoved)` and `ErrConflict`, branch unmoved, the message names both short SHAs.
  - `TestCommitCodeMergeParentNotMainTip` (existing, older commit `m.base` is an ancestor of main and `new.go` is untouched): now succeeds, so change it to use a SHA that is not an ancestor (a commit on another branch) and expect `ErrMergeParent`.
  - Edge: main advances only under `.ard/`; deletion of a declared path changed by main; unknown parent SHA gives `ErrMergeParent`.
- `internal/worker/loop_test.go`: add `"main moved": {committer.ErrMainMoved, ...}` to `TestPushFailures` or a sibling test: the job ends with a hold (needs-human) and not `CauseNoProcess`, with no `executor:failed`.

### Risk
Medium. Security-sensitive committer code that writes to `main`-derived trees. A wrong overlap check could silently revert upstream changes, hence the declared-path check against `ChangedPaths`. The error type is a new public sentinel but wraps the existing one. No protected paths (`merge.protected_paths`) are touched. Issue #684 edits the same file (`merge.go`), so the branches may conflict.

### Size
M. Files: `internal/committer/errors.go`, `internal/committer/merge.go`, `internal/committer/merge_test.go`, `internal/worker/run.go`, `internal/worker/loop_test.go`. Also adjust the merge-parent sentence in `docs/proposal.md` (the conflict round paragraph says the lane refuses unless main equals `MergeParent`).
