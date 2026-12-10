---
role: engineer
status: done
attempt: 1
---
The committer's merge lane no longer rejects a worker branch when main has advanced past the merge parent. If no declared path changed on main, it merges onto the new tip. If main changed a declared path, the job ends with a hold so a new conflict round starts, not `executor:failed`.

## Changes
- internal/committer/errors.go: new `ErrMainMoved`, which wraps `ErrConflict`.
- internal/committer/merge.go: `runMerge` checks that the merge parent is an ancestor of main's tip and then checks declared paths with `ChangedPaths`. It recovers when none changed, and logs both commits and the recovery. It returns `ErrMainMoved` naming both commits when a declared path changed. A parent that is not an ancestor stays `ErrMergeParent`.
- internal/worker/run.go: `ErrMainMoved` ends the job with a hold, not a `no_process` failure.
- internal/committer/merge_test.go: added clean-advance, conflicting-advance and unknown-parent tests. The not-main-tip test now uses a non-ancestor commit.
- internal/worker/loop_test.go: `TestPushMainMovedHolds`.
- docs/proposal.md: the code lane paragraph describes the new behaviour.

## Testing
`go test ./internal/committer/ ./internal/worker/` passes. I did not run `make lint`.

## Open issues
- I did not trace whether a hold on a PR-less job leads to a conflict round. The merger requests rounds from a computed conflict on an open PR. If the branch was never pushed, a person re-queues the job.
- Issue #684 also edits merge.go, so the two branches may conflict.
