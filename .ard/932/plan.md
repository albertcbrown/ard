# Plan for #932

## Implementation

### Steps
1. `internal/executor/workspace/fs.go` (lines 34, 38, `ChmodWritable`): it is best-effort and has no error return. Make the discards explicit: `_ = os.Chmod(...)` with a one-line comment ("best effort; RemoveAll reports the real failure"). Signature unchanged.
2. `internal/executor/workspace/populate.go` (lines 50 and 102, `defer r.Close()` on an `*os.Root`): replace with `defer func() { _ = r.Close() }()`. The root is only used for writes that are already checked, and the close error on a handle that was not written through is not actionable. Comment why.
3. `internal/executor/workspace/prepare.go`, in the failure `defer` of `Prepare`:
   - line 61, `RemoveAllWritable(wt)`: the function is already returning `err`, so join: `if rerr := RemoveAllWritable(wt); rerr != nil { err = errors.Join(err, rerr) }`, as the line above does for `WorktreeRemove`.
   - line 62, `w.git.WorktreePrune(...)`: use `_ =` with a comment (best-effort prune on the failure path; keep `context.WithoutCancel`).
   - line 65, `RemoveAllWritable(p)` in the `created` loop: join the error into `err` the same way.
   - line 112, `f.Close()` on a freshly created empty file: check it, `if err = f.Close(); err != nil { return h, fmt.Errorf("close log %s: %w", p, err) }`. Add `p` to `created` before the close, so the deferred cleanup removes the file.
   - line 129, `Discard`, `os.Remove(p)`: handle `err` as follows. Ignore `os.IsNotExist` and otherwise join the error into the returned `err` with `errors.Join(err, rerr)`. Use `errors.Is(rerr, fs.ErrNotExist)`; add the `io/fs` import if it is missing.
4. `internal/executor/workspace/remove.go`:
   - line 31 (`RemoveAllWritable(h.Worktree)` in the `WorktreeRemove` failure branch): append the error to `errs` like the sibling branch.
   - line 68 (`os.Remove(dirs[i])`): this is intentionally best-effort (the comment says it fails when the directory is not empty). Use `_ = os.Remove(dirs[i])` and keep the comment.
5. Test files, with `t.Helper`-style fatal checks and no behaviour change:
   - `populate_test.go:117` `os.Mkdir`: `if err := os.Mkdir(...); err != nil { t.Fatal(err) }`.
   - `prepare_test.go:27` `os.RemoveAll(dir)`: it is in cleanup, so use `_ =` or `t.Cleanup` with a logged error. Lines 72 and 73 `os.MkdirAll` and `os.WriteFile`: check and `t.Fatal`.
   - `sidecar_test.go:38` `os.WriteFile(marker, nil, 0o644)`: check and `t.Fatal`.
6. Run `golangci-lint run ./internal/executor/workspace/...` (`make lint`) and confirm there are no errcheck findings. Then run `make test`.

### Network inputs
None.

### Test plan
- Existing tests in `internal/executor/workspace` (`prepare_test.go`, `populate_test.go`, `sidecar_test.go`, and the remove tests) must still pass: `go test ./internal/executor/workspace/...`; the full command is `make lint test`.
- New case in `prepare_test.go`, `TestDiscardJoinsRemoveError`: Discard of a handle whose log path is already gone returns nil (the not-exist case is ignored).
- Failure case: if the existing `Prepare` failure-cleanup tests cover a failing step, assert that the cleanup still removes the worktree and created files. Add a case only if none does.
- Edge: `Discard` with empty `LogPath` and `StdoutPath` still skips the removal.

### Risk
Low. It is one internal package, and there are no public interface or signature changes, no migrations and no protected paths. The only behaviour change is that cleanup failures in `Prepare` and `Discard` now appear in the returned error where they were silently lost. The best-effort paths keep explicit `_ =` discards so cleanup never gains a new failure path. There is no concurrency change.

### Size
S to M (about 40 to 70 changed lines). Files: `internal/executor/workspace/fs.go`, `populate.go`, `prepare.go`, `remove.go`, `populate_test.go`, `prepare_test.go`, `sidecar_test.go`.
