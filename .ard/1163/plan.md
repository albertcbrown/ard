# Plan for #1163

## Implementation

### Steps
1. Create `internal/gitx/worktree_state_test.go` (new, package `gitx`, so it does not collide with 1164/1165 edits to existing test files). Reuse `gittest.NewRemote`, `gittest.Run`, and the `stage` helper from `gitx_test.go`; construct with `New("")`.
2. Add `TestDirtyPaths`: calls `Git.DirtyPaths` (`internal/gitx/gitx.go:146`). Covers a clean tree (nil result), a modified tracked file, a staged new file, an untracked file inside a subdirectory (`--untracked-files=all`), pathspec filtering (a dirty file outside the pathspec is excluded), a staged rename (`git mv`, result holds the new path only, which exercises the `R`/`C` skip), and a bad dir (error wrapped "gitx: status").
3. Add `TestCleanAll`: calls `Git.CleanAll` (`internal/gitx/local.go:330`). Create an untracked file, an ignored file (with `.gitignore` committed) and a nested git repo directory. After `CleanAll` all three are gone, tracked files remain, and an error is returned for a non-repo dir.
4. Add `TestAddForce`: calls `Git.AddForce` (`internal/gitx/local.go:338`). Commit a `.gitignore` ignoring `*.log`, write `x.log`. A plain `git add` fails, while `AddForce` stages it (check `git diff --cached --name-only`). Also check literal pathspecs: a file named `a*b` is staged without staging `axb`. Check an error for a non-repo dir.
5. Do not change production code.

### Network inputs
None.

### Test plan
Run `go test ./internal/gitx/ -run 'TestDirtyPaths|TestCleanAll|TestAddForce' -count=1`, then `make lint test`. Cases are listed in the steps (all in `internal/gitx/worktree_state_test.go`). Edge cases: clean tree, renames, ignored files, nested repos, glob characters in names. Failure cases: a non-repo dir for each method. Keep all tests free of network access and use `t.TempDir` through gittest.

### Risk
Low. Test-only, one new file, no public interface or protected path change. Tests invoke the real git binary, so they need git on PATH, as the existing tests do.

### Size
S, under about 150 lines (arguably S/M). Files: `internal/gitx/worktree_state_test.go` (new).
