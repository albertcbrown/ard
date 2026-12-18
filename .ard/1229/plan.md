# Plan for #1229

## Implementation

### Steps

Likely cause of the false `cleaned_at` (to confirm with a failing test first): `Reaper.retainOne` (`internal/reaper/retention.go`) calls `MarkCleaned` even when `decodeHandle` (`internal/reaper/finish.go:415`) returns ok=false (no stored handle, e.g. a job killed by `controller_restart` before `SetHandle`, or a handle without Worktree/Home). Nothing is removed, yet the row is marked. Also `workspace.Remove` (`internal/executor/workspace/remove.go`) removes only `h.Worktree` and `h.Home`; with an empty path `os.RemoveAll("")` succeeds silently, and it never touches step entries.

1. `internal/executor/workspace/remove.go`: add `func (w *Workspace) RemoveJobEntries(ctx context.Context, repo, jobID string) error` (new). It lists `<root>/work/<owner>/<repo>/` and removes (via `RemoveAllWritable`) every entry that is `jobID`, `jobID.home`, `jobID t<n>`, `jobID f<n>` or the `.home` of those (use the `jobSuffix` rule; move/export `jobSuffix`/`ownEntry`/`isULID` from `internal/executor/local/outside.go` into `workspace`, e.g. `workspace.OwnEntry`, and have local call it). Also make `Remove` derive Worktree/Home from the handle's JobID via `WorktreePath`/`HomePath` when they are empty, and return an error (not nil) if a path still exists after removal. Log `executor.cleanup_failed` (job, path, error) on failure.
2. `internal/executor/local/proc_unix.go` `Local.Cleanup` (line ~284): after `ws.Remove`, call `RemoveJobEntries` for the job's step entries unless `o.KeepWorktree`. Keep errors joined so the reaper sees failure.
3. `internal/executor/local/local.go` (+ `executor` interface file if suitable): add `func (l *Local) WorkEntries(ctx) ([]WorkEntry, error)` and `func (l *Local) RemoveEntry(ctx, name string) error` (new), or a single `SweepOrphans(ctx, known func(jobID string) Verdict, dryRun bool)` on `*Local`; the kube executor does not implement it. In `internal/reaper/reaper.go` declare an optional `Sweeper` interface and type-assert `r.d.Executor` to it, so `kube.Executor` needs no change.
4. `internal/reaper/retention.go`: in `retainOne`, when the handle is missing or not decodable, still call cleanup by job id (build a minimal `executor.Handle{JobID: sj.ID}` so the id-derived paths are removed). Call `MarkCleaned` only after Cleanup returned nil; on error log `executor.cleanup_failed` (job, path, error) and return it, leaving `cleaned_at` NULL so the next tick retries.
5. New `internal/reaper/sweep.go`: `func (r *Reaper) sweepOrphans(ctx) []error`, run from `Tick` every N ticks (new const `sweepEvery`, like `pruneEvery`; also once on the first tick) after `retain`. For each work-dir entry, strip the step suffix and `.home` to get the base job id, then look it up with `Store.Job` (add it to the `Store` interface; `FinishStore` already has `Job`). Remove when: the id is unknown (`state.ErrNotFound`), or the job is not running, `ended_at`/`keep_until` retention has passed and `cleaned_at` is set. Never remove: running jobs, jobs with a held pool slot, jobs whose `keep_until` is in the future, and (to protect `ard:keep`) any job whose retention has not passed; the sweep never calls GitHub, so keep is honoured through `keep_until`, which `retainOne` extends. Also skip entries newer than `LogRetention`-independent grace (suggest 1 hour mtime) so a freshly prepared job whose row is not written yet is safe, and skip `lanes`, and the entry of the job running this sweep (the reaper's own job id if any). Honour dry-run: when `r.d.Effects.DryRun()`, log only (`reaper.sweep_would_remove`). Log once per removal (`reaper.sweep_removed`: entry, job, reason).
6. Add `state.Store.JobsByIDs` or use `Job` per entry; no schema change.
7. `docs/proposal.md` (worker flow, step 3 "Retention", line ~359): state that step artefacts (`<id>t<n>`, `<id>f<n>` and their homes) go with their job, that `cleaned_at` is set only after removal succeeded or the paths were gone, that a failed removal is retried each tick, and that the sweep removes orphans (no job row, or cleaned and past retention) and runs every `sweepEvery` ticks. Check `docs/site` for a Retention mention and update it.

### Network inputs
None.

### Test plan
Command: `go test ./internal/reaper/... ./internal/executor/... ./internal/state/...`, then `make lint test`.
- `internal/reaper/retention_test.go` (table-driven, existing harness): cleanup error leaves `cleaned_at` NULL and the next tick retries then marks; job with no decodable handle still has `<id>` and `<id>.home` removed by id; keep extended job untouched.
- `internal/executor/workspace/remove_test.go`: job with `<id>t1`, `<id>f2`, `<id>t1.home`, `<id>f2.home` all removed, other jobs' entries kept; read-only (0555) Go module cache inside a home removed; empty-Worktree handle removes by id; paths that remain after removal return an error.
- `internal/reaper/sweep_test.go`: orphan `<ulid>t1.home` with no row removed; running job's worktree and home kept; job with future `keep_until` kept; cleaned past-retention job's leftovers removed; non-job entry (`lanes`) and recent entry kept; dry-run removes nothing and logs; unknown suffix names ignored.
- `internal/executor/local` tests for `Cleanup` removing step entries (extend `local_test.go`).
- Edge: job id that is a prefix of another id; symlink inside a home is not followed.

### Risk
Medium. The sweep deletes directories in a shared work directory (security- and data-sensitive); mitigated by the strict name match, running/keep/grace guards and dry-run. No protected paths (`.github/`, CLAUDE.md, etc.) and no migrations or public interfaces beyond new optional methods. Moving `jobSuffix` touches `internal/executor/local`. Plan #1218 also edits `internal/reaper/harness_test.go` and #1216 edits `internal/executor/workspace/remove_test.go`, so expect merge conflicts.

### Size
L (roughly 500 to 800 changed lines including tests). Files: `internal/executor/workspace/remove.go`, `remove_test.go`, `internal/executor/local/outside.go`, `proc_unix.go`, `local.go`, `local_test.go`, `internal/reaper/retention.go`, `reaper.go`, `sweep.go` (new), `sweep_test.go` (new), `retention_test.go`, `harness_test.go`, `docs/proposal.md`.
