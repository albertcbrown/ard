---
role: engineer
status: done
attempt: 1
---
Recovers a lane worktree left half-added by an interrupted `git worktree add`. Before each committer worktree add, an entry whose directory is missing and whose lock reason is exactly `initializing` is unlocked and pruned, then the add runs once.

## Changes
- `internal/gitx/local.go`: new `RecoverStaleWorktree`. Under the worktree lock it reads `<common>/worktrees/*/gitdir` and `locked`, acts only on the entry for the given path, and never touches other entries.
- `internal/committer/committer.go`: new `core.worktreeAdd` runs recovery, logs `committer.lane_recovered`, then adds. A recovery error is logged as `committer.lane_recovery_failed` and the add reports the real git error.
- `code.go`, `merge.go`, `init.go`, `committer.go`: the four worktree adds use `worktreeAdd`.
- Tests: `TestRecoverStaleWorktree` (gitx), `TestCommitRecoversInterruptedLaneAdd` and `TestCommitLeavesOtherLockedLane` (committer, in `lane_recover_test.go`); `newCodeEnv` in `code_test.go` is split so a test can supply its own env.

## Testing
`go test ./internal/gitx/... ./internal/committer/...` passes. `go vet` on both packages is clean. Cases: half-added, other lock reason, empty reason, directory exists, unlocked, other lane's entry, no worktrees dir.

## Open issues
- Init is also covered by the recovery, as the plan says; the issue only names lanes.
- No doc list of committer log events was found, so no doc change. `docs/proposal.md` mentions committer names but I did not find an event list.
- I did not run the full `make lint test`, only the two packages.
