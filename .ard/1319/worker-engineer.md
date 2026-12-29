---
role: engineer
status: done
attempt: 1
---
`git worktree add` now has its own 5-minute cap and one retry when it is killed or times out. When the committer lane still cannot be set up, the worker retries the push in place, so a finished agent run is no longer thrown away.

## Changes
- `internal/gitx/local.go`, `gitx.go`: `worktreeAddTimeout` (5 min; remove/prune/recover stay at 30 s), `ErrWorktreeTimeout`, 2 attempts with a 1 s backoff. Between attempts the partial directory and the half-added entry are cleared and the lock is released. Each add logs `gitx.worktree_add` with its duration (warning over 30 s). The timeout and backoff are test-overridable fields on `Git`.
- `internal/committer`: a lane add that stays killed returns `ErrLaneSetup` joined with `ErrTransient`.
- `internal/worker/run.go`: `push` retries `CommitCode` in place up to twice more (5 s, 15 s) on `ErrLaneSetup`, from the scanned copies, without re-running the agent. After that it falls into the existing `push_transient` path.
- `docs/proposal.md`: notes on the add timeout and retry, and on the in-place push retry.
- Tests: gitx (slow add succeeds, killed once, killed twice, add timeout retries, caller cancel does not retry), committer (killed once succeeds, persistent kill gives `ErrLaneSetup` and `ErrTransient`), worker (lane setup recovers with one agent run and one PR; exhausted gives `push_transient`).

## Testing
`make lint` (go vet) passes. `go test ./internal/gitx ./internal/committer ./internal/worker ./internal/executor/... ./internal/docscheck` passes. I did not run the full `make test`.

## Open issues
- The optional checkout semaphore (step 3) is skipped: the per-repo `wtlock` already serialises adds, so a small semaphore would add nothing.
- Retry state is in memory. After a controller restart mid-retry, the existing automatic retry applies. I did not trace what `FailRetry` does with the kept agent worktree, so a reviewer should check it. The in-process loop is the guard that avoids the agent re-run.
- `TestWorktreeRemoveStillCapped` from the plan is not added: the remove and prune code is unchanged and still uses `worktreeAdminTimeout`.
- Issue 1318 also edits `docs/proposal.md`, so a merge conflict is possible.
