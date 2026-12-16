# Plan for #1161

## Implementation

### Steps
1. New file `internal/executor/local/docker_running_test.go` (package `local`): add `TestDockerRunning`, table-driven, using a script-based docker stand-in as in `TestContainerCPUThroughDocker` (`docker_stats_test.go`). Build `l, _ := New(Options{Root: t.TempDir(), DockerBin: bin})` and call `l.dockerRunning(ctx, executor.Handle{Container: "ard-x"})`. It covers `Local.dockerRunning` (`docker.go:174`) and also checks the argv (`inspect -f {{.State.Running}} ard-x`).
2. In the same file add `TestStatusOrphanedDockerContainer` (optional but cheap): a handle with `Kind: "docker"`, `PID` non-zero and unknown to the tracker, `Worktree` set, and a fake docker that prints `true`. Expect `Orphaned` and `Alive`. With the output `false`, expect `Gone`. This exercises the caller at `proc_unix.go:274`. Check the exact method name and handle fields in `proc_unix.go` before writing it.
3. New file `internal/executor/local/logs_tail_test.go` (or extend `local_test.go` if a tail test already exists there): `TestLogsTailLines` writes a 5-line log file, calls `l.Logs(ctx, h, executor.LogsOptions{TailLines: 2})` and reads the result. This runs `bytesReader` (`bytesreader.go:8`) through `Local.Logs` (`local.go:244`). Do not delete the helper: it is used.

### Network inputs
None.

### Test plan
- `TestDockerRunning/running`: fake docker prints `true\n`, expect true (`docker_running_test.go`).
- `.../stopped`: prints `false`, expect false.
- `.../error`: script exits 1 (or `DockerBin: /bin/false`), expect false.
- `.../garbage`: prints `maybe`, expect false.
- `TestStatusOrphanedDockerContainer`: as in step 2.
- `TestLogsTailLines`: tail 2 of 5 lines returns the last two lines. Edge cases: `TailLines` larger than the file returns all lines; a missing log file returns an error.
- Command: `go test ./internal/executor/local/...`, then `make lint test`. Confirm coverage with `go test -coverpkg=./... ./internal/executor/local/ -run 'DockerRunning|Orphaned|LogsTail'`.

### Risk
Low. Test-only, no production code change, no protected paths. No network or Docker needed. Issue #1160 touches the same package, so use new test files to avoid merge conflicts, and avoid name clashes with its helpers.

### Size
S. Files: `internal/executor/local/docker_running_test.go` (new), `internal/executor/local/logs_tail_test.go` (new).
