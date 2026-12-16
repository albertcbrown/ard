# Plan for #1165

## Implementation

### Steps
1. New file `internal/gitx/rmcached_test.go` (package `gitx`; a separate file so it does not conflict with the tests for #1163 and #1164 in the same package). Add `TestRmCached(t *testing.T)` with `ctx := context.Background()`, `g := New("")`, and a fresh clone from `gittest.NewRemote(t)` per subtest. Reuse the existing helpers `stage` (gitx_test.go), `gittest.Run` and `g.Commit`/`author`, `g.StagedPaths`. Reason: the scanner needs a test that calls `Git.RmCached` by name (`internal/gitx/local.go:347`).
2. Subtests (table-driven where it fits):
   - "tracked path": stage and commit `a.txt`, call `g.RmCached(ctx, clone, "a.txt")`, expect no error, `a.txt` still on disk, and `g.StagedChanges` returns one change with Path `a.txt` and Status `'D'`.
   - "untracked path ignored": write `u.txt` without adding it, call `RmCached`, expect no error and no staged changes.
   - "literal pathspec": commit `a.txt`, call `RmCached` with `"*.txt"`, expect no error and nothing staged, because `--literal-pathspecs` does not expand globs.
   - "multiple paths": commit `a.txt` and `b.txt`, remove both in one call, expect two `D` changes.
   - "error": call with a non-repository `t.TempDir()`, expect an error whose message contains `gitx: rm`.
3. Run `go test ./internal/gitx -run TestRmCached -count=1`, then `make lint test`.

### Network inputs
None.

### Test plan
The cases are the subtests in step 1, all in `internal/gitx/rmcached_test.go`. Test command: `go test ./internal/gitx/...`, then `make lint test`. Edge cases: untracked path, glob characters taken literally, several paths in one call. Failure case: a directory that is not a git repository. No network is used.

### Risk
Low. This adds a test only and changes no production code. No protected paths, public interfaces, migrations or concurrency are involved.

### Size
S, about 70 lines. Files touched: `internal/gitx/rmcached_test.go` (new).
