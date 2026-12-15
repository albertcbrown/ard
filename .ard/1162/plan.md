# Plan for #1162

## Implementation

### Steps
1. `internal/executor/workspace/remove_test.go` (existing, `//go:build unix`; has `mustMkdir`, `roTree`): add `TestChmodReadOnly`. Build a temp tree with a regular file (0644), an executable (0755), a subdirectory with a file and a symlink to a file outside the tree. Call `ChmodReadOnly(root)`, then assert no `0o222` bits remain on the root, files and dirs (exec bit kept), the symlink target outside the tree is unchanged, and `ChmodReadOnly` on a missing root returns an error. Register `t.Cleanup(func(){ _ = RemoveAllWritable(root) })` so `t.TempDir` cleanup works. Reason: the function is named by no test.
2. `internal/executor/workspace/populate_test.go` (existing, package `workspace`): add `TestMakeHome` with subtests: (a) success: `MakeHome(t.TempDir())` returns `filepath.Join(home, ConfigDirName)`, and both `home/tmp` and the config dir are directories with perm 0o700 (set `syscall.Umask`-free check; 0700 survives any normal umask); (b) config dir already exists: pre-create `home/.claude`, expect an error containing "create config dir"; (c) `home` is a regular file: expect an error containing "create home". Reason: covers all 8 statements.
3. `internal/executor/workspace/sidecar_test.go` (existing, package `workspace`): add `TestDefaultSidecarURL`: `defaultSidecarURL("owner/repo")` equals `https://github.com/owner/repo.git`. Also add `TestNewDefaultsSidecarURL`: `New(Options{Root: t.TempDir(), Git: nopGit{}})` (nopGit is in remove_test.go; check its build tag matches, otherwise use `recGit`), then assert `w.sidecarURL("o/r")` is the same URL. This runs the function via the real default path.
4. Run `go test ./internal/executor/workspace/ -cover`, then `make lint test`. No production code changes.

### Network inputs
None.

### Test plan
- `TestChmodReadOnly` (remove_test.go): tree with file/exec/subdir/symlink; expect write bits cleared, exec bits kept, symlink target untouched; missing root gives an error.
- `TestMakeHome` (populate_test.go): success, existing config dir, home is a file.
- `TestDefaultSidecarURL` and `TestNewDefaultsSidecarURL` (sidecar_test.go): expected URL `https://github.com/owner/repo.git`.
- Command: `go test ./internal/executor/workspace/`, then `make lint test`. Tests are table-driven where natural and use no network. Running as root would bypass permission checks only for writes, not for mode assertions, so mode assertions are safe.

### Risk
Low. Test-only change in one package; no protected paths, public interfaces, migrations or concurrency touched.

### Size
S (about 90 lines added; under 100). Files: internal/executor/workspace/remove_test.go, populate_test.go, sidecar_test.go.
