# Plan for #1289

## Implementation

### Steps
1. Edit `internal/executor/workspace/entries_test.go` (existing, `//go:build unix`): add `TestWorkEntries`, table-driven or sequential subtests, calling `w.WorkEntries(ctx)` by name on a `Workspace` built with `New(Options{Root: root, Git: nopGit{}})`. Reuse the existing `mustMkdir` helper (remove_test.go). Reason: the scanner needs a test that names the method and executes its statements.
   - `missing work dir`: fresh `t.TempDir()` root, no `work/`; expect `nil, nil` (covers the `os.ErrNotExist` branch).
   - `lists entries across owners and repos`: create `work/o1/r1/<a>`, `work/o1/r2/<b>`, `work/o2/r1/<c>` (dirs) and a regular file in a repo dir; expect every entry with `Name`, `Path` = joined path, non-zero `ModTime`. Sort results by `Path` before comparing (ReadDir order is per directory only).
   - `skips non-directories`: a regular file at `work/stray` and at `work/o1/stray`; expect it absent from results (covers both `!IsDir` continues).
   - `work is a file`: create `work` as a regular file; expect a non-nil error that is not `ErrNotExist` (covers the `return nil, err` branch).
   - `unreadable owner or repo dir is skipped`: `os.Chmod(dir, 0)` on one repo dir, restore in `t.Cleanup`; skip if `os.Geteuid() == 0`; expect the other repos' entries still returned and no error.
   Do not touch other functions. #1288 has landed: `TestIsULID`, `TestJobSuffix` and `TestOwnEntry` already exist in this file, so add `TestWorkEntries` as its own block after them. Regular files inside a repo dir are listed as entries (only owner and repo levels skip non-directories).
2. Run `go test ./internal/executor/workspace/ -run TestWorkEntries -cover`, then `make lint test`.

### Network inputs
None.

### Test plan
- Cases are listed in step 1; file `internal/executor/workspace/entries_test.go`.
- Command: `make lint test` (targeted: `go test ./internal/executor/workspace/`).
- Edge cases: missing root, file where dir expected, unreadable dir (skipped as root), empty repo dir returns no entries.
- Failure case: the `work` file case returns an error.

### Risk
Low. Test-only change, no protected paths, no public interface or behaviour change. The permission test is the only environment-sensitive case (skipped for root).

### Size
S. Files touched: `internal/executor/workspace/entries_test.go` (about 80 lines added).
