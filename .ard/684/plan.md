# Plan for #684

## Implementation

### Steps
1. `internal/gitx/local.go` (new func): `func (g *Git) RecoverStaleWorktree(ctx context.Context, repoDir, path string) (bool, error)`.
   Under `g.worktreeLock` (same lock and 30 s `worktreeAdminTimeout` as `WorktreeAdd`), get `commonDir` via the existing `g.commonDir`, then scan `<commonDir>/worktrees/*/gitdir` (each holds the absolute `<path>/.git` of the worktree). Match entries whose `gitdir` content, with `/.git` trimmed, equals `filepath.Clean(path)` exactly. For a match, return `(false, nil)` unless ALL hold: (a) `os.Lstat(path)` reports not-exist, (b) `<entry>/locked` exists and its content trimmed of whitespace is exactly `initializing`. Only then run `git worktree unlock <path>` and `git worktree prune` (via `g.run`), and return `(true, nil)`. Never touch other entries, never remove files by hand. Reason: this is the exact state git leaves when `worktree add` is interrupted, and the lock reason is read straight from the bare clone's metadata. An entry whose `gitdir` file is missing or unreadable is left alone. Read errors other than not-exist are returned wrapped (`gitx: recover worktree %s: %w`).
2. `internal/committer/committer.go` (new method): `func (l *core) addWorktree...` is NOT reused (name taken by `lane.addWorktree`), so add `func (c *core) worktreeAdd(ctx context.Context, path, ref string, attrs ...any) error` on `core` (it has `g`, `cfg.RepoDir`, `log`). It calls `c.g.RecoverStaleWorktree` first; if it returns true, log `c.log.WarnContext(ctx, "committer.lane_recovered", "path", path, "reason", "initializing")` (plus any attrs such as branch); a recovery error is logged at warn level and ignored, so the add reports the real git error. Then call `c.g.WorktreeAdd` once; if the add fails and nothing was recovered, return its error unchanged (the "other lock reason" case). The retry-once requirement is met because recovery runs before the single add; do not loop.
3. Replace the four `WorktreeAdd` calls with `worktreeAdd`: `internal/committer/code.go:267` (create), `internal/committer/committer.go:601` (`lane.addWorktree`), `internal/committer/merge.go:54`, `internal/committer/init.go:145`. Check how `lane` and `initializer` reach the core (`l.cfg`, `i.c`) and call through it; the existing WorktreeRemove-before-add stays unchanged.
4. Docs: no documented list of committer log events was found by search (`committer.cleanup_failed` appears in no doc); if the worker finds one with `grep -rn committer\\. docs/`, add `committer.lane_recovered` there. Otherwise no doc change.

### Network inputs
None.

### Test plan
Command: `make lint test` (or `go test ./internal/gitx/... ./internal/committer/...`). Table-driven, no network, using the existing `gittest` helpers.
- `internal/gitx/gitx_test.go` `TestRecoverStaleWorktree`:
  - "half-added": add a worktree to a clone/bare repo, `rm -rf` its directory, write `initializing` (with trailing newline) into `<common>/worktrees/<name>/locked`; expect `(true, nil)`, and `git worktree list` no longer shows it, and a following `WorktreeAdd` at the same path succeeds.
  - "locked other reason": same but locked reason `portable drive`; expect `(false, nil)`, entry and lock file unchanged.
  - "locked with no reason": empty `locked` file; expect `(false, nil)`.
  - "directory exists, locked initializing": expect `(false, nil)`, entry untouched.
  - "unlocked missing": expect `(false, nil)` (ordinary prune handles it).
  - "other lane's entry": a second missing, `initializing`-locked entry at a different path stays after recovering the first.
  - "no entries / no worktrees dir": `(false, nil)`.
- `internal/committer/committer_test.go` (or a new `lane_recover_test.go`):
  - `TestCommitRecoversInterruptedLaneAdd`: build the half-added state at the lane's worktree path (`l.wt`), run a commit through the lane (create and update paths); expect success and one `committer.lane_recovered` record in a captured slog handler.
  - `TestCommitLeavesOtherLockedLane`: same with reason `other`; expect the commit returns an error containing `missing but locked`, the entry is still locked, and no `committer.lane_recovered` record.
- Edge: a recovery failure is not fatal and the add's own error is returned.

### Risk
Low to medium. It touches the shared worktree path used by every committer lane, but only acts on one narrow state. Unlock and prune run under the existing `wtlock` exclusive lock, so no concurrency change. No protected paths, public interfaces or migrations; `merge.protected_paths` in `.ard/config.yaml` is not touched. Security: the lock reason must match exactly and the path must match the lane's own path, so an entry cannot be unlocked by another lane.

### Size
M (about 150 to 250 changed lines including tests). Files: `internal/gitx/local.go`, `internal/gitx/gitx_test.go`, `internal/committer/committer.go`, `internal/committer/code.go`, `internal/committer/merge.go`, `internal/committer/init.go`, `internal/committer/committer_test.go`.
