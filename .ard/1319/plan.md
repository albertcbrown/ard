# Plan for #1319

## Implementation

### Steps
1. `internal/gitx/local.go`: add `const worktreeAddTimeout = 5 * time.Minute` (new) next to `worktreeAdminTimeout`, which stays 30s for remove/prune/recover. Add exported `var ErrWorktreeTimeout` (new): "git worktree add killed or timed out". In `(*Git).WorktreeAdd` use `worktreeAddTimeout`, log the duration with `slog` (`gitx.worktree_add`, fields path, ms; Warn when over 30s). When the run fails with a killed signal or `context.DeadlineExceeded` (and the caller's ctx is still live), wrap the error with `ErrWorktreeTimeout`. Make the timeout a field (new `Git.addTimeout`, default the const) so tests can shorten it. Check `Git` in `internal/gitx/gitx.go` for how `run` reports signal kills and for the logger.
2. `internal/gitx/local.go`: retry inside `WorktreeAdd` up to 2 attempts total when the failure is `ErrWorktreeTimeout`. Before the second attempt, clear the half-added entry (the body of `RecoverStaleWorktree` logic, without retaking the lock, so factor out a private helper) and remove a partial directory at `path`; wait a short backoff (1s, ctx-aware; test hook field for the delay). Release the lock between attempts so other lanes are not starved.
3. Optional, small: in `internal/gitx/local.go`, a package-level semaphore (`chan struct{}` sized 4, new `addSlots`) acquired in `WorktreeAdd` before the lock and ctx-aware. The existing `wtlock` already serialises adds per repo, so confirm whether it adds anything; if it does not, skip it and say so in the PR.
4. `internal/committer/committer.go` `(*core).worktreeAdd`: map `gitx.ErrWorktreeTimeout` to `exhausted(err)` (the `ErrTransient` wrapper) so `CommitCode` returns `committer.ErrTransient` for a killed lane setup. Update the "The add itself runs once" comment.
5. `internal/worker/run.go` `(*job).push`: when `CommitCode` fails with `committer.ErrTransient` and the cause is lane setup (nothing was pushed; add a sentinel `committer.ErrLaneSetup`, new, joined in step 4), retry `CommitCode` in place on the next tick (bounded, e.g. 3 tries with backoff 5s/15s, ctx-aware) from the job's already scanned copies (`Verdict.Commit[].Copy`) before calling `finishWithPR`. The agent is not re-run, so the 14-minute result is kept. If the tries run out, fall through to the existing `CausePushTransient` path. The worker must check what `FailRetry` does with the agent worktree; if the retry re-runs the agent, keep this in-process loop as the guard against that and record it in Open issues.
6. `internal/executor/workspace/prepare.go` line ~79: no change needed, as `WorktreeAdd` now retries and `ErrClone` is already transient (`clone_failed`). Confirm `internal/executor/local/git.go` `execGit.WorktreeAdd` just delegates.
7. `docs/proposal.md`: in "Executors and the Reaper" and the committer part of "Worker loop", note the 5-minute add cap vs the 30s admin cap, the 2-attempt retry, and the in-place push retry that keeps the agent's result. Run the docscheck tests, since `internal/docscheck` validates the doc.

### Network inputs
None.

### Test plan
Command: `make lint test` (CLAUDE.md, Makefile). Scope first: `go test ./internal/gitx ./internal/committer ./internal/worker ./internal/executor/...`.
- `internal/gitx/gitx_test.go` `TestWorktreeAddSlowSucceeds`: fake git (script on PATH via the existing gittest helpers) sleeps past a test-shortened admin cap but under the add cap; expect success.
- `TestWorktreeAddRetriesAfterKill`: fake git killed on the first call, succeeds on the second; expect nil, two calls, and the half-added entry cleared.
- `TestWorktreeAddKilledTwice`: both attempts are killed; expect `errors.Is(err, ErrWorktreeTimeout)`.
- `TestWorktreeAddCallerCancel`: parent ctx cancelled; no retry, and the error is not `ErrWorktreeTimeout`.
- `TestWorktreeRemoveStillCapped`: remove and prune keep the 30s cap.
- `internal/committer`: a lane add killed once and then succeeding leaves `CommitCode` successful; a persistently killed add returns an error matching `ErrTransient` and `ErrLaneSetup`.
- `internal/worker/loop_test.go`: the agent finishes `done`, the first `CommitCode` returns `ErrLaneSetup`, the second succeeds; expect the job finishes with a PR, the agent ran once, and no `ard:executor:failed`. A variant where every try fails ends as `push_transient`, not `no_process`.
- Edge: the log line carries the duration.

### Risk
Medium. The change touches shared git helper code used by every lane, with locking (retry must release and retake the wtlock) and the worker's push path; no protected paths (`.github/`, CODEOWNERS), migrations or public CLI interfaces. A longer cap holds the repo-wide lock longer under a hung git. The retry state lives in memory, so a controller restart mid-retry falls back to the existing retry handoff.

### Size
M to L (about 250 to 400 changed lines, mostly tests). Files: internal/gitx/local.go, internal/gitx/gitx.go, internal/gitx/gitx_test.go, internal/committer/committer.go, internal/committer/*_test.go, internal/worker/run.go, internal/worker/loop_test.go, docs/proposal.md.
