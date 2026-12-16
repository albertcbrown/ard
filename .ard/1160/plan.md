# Plan for #1160

## Implementation

### Steps
1. New file `internal/executor/local/coverage_gaps_test.go` (package `local`, `//go:build unix`, matching `hostwarn_test.go`; a separate file avoids conflicts with the #1161 plan, which also tests near docker.go). Tests only, no production change.
2. `TestExecGit`: table over bin `""` and `"git"`. Call `ExecGit(bin)`, assert the result is non-nil and that `RevParse(ctx, repo, "HEAD")` on a repo made in `t.TempDir()` (`git init`, one commit via `exec.Command` with identity env set) returns the commit sha. Add a failure case: `RevParse` of an unknown rev returns an error. Skip if git is not on PATH. This calls `ExecGit` by name and runs its bin-defaulting branch. Case `bin: "/custom/git"` asserts `ExecGit(...).(execGit).bin` equals it.
3. `TestHostReach`: assert the list is non-empty, contains `~/.config/gh` and the `ARD_GITHUB_PRIVATE_KEY_FILE` entry, and that mutating the returned slice does not change a second call (documented "fresh slice").
4. `TestDockerKill`: follow `TestContainerCPUThroughDocker` in `docker_stats_test.go`. Write a fake `docker` shell script into `t.TempDir()` that appends `"$@"` to an args file. Build `New(Options{Root: t.TempDir(), DockerBin: bin})`, call `l.dockerKill("TERM", executor.Handle{Container: "ard-x"})`, and assert the args are exactly `kill --signal TERM ard-x`. Second case: `DockerBin: "/bin/false"` must not panic or return anything (best-effort). dockerKill is synchronous, so no waiting is needed.
5. Run `go test ./internal/executor/local/ -run 'TestExecGit|TestHostReach|TestDockerKill' -cover`, then `make lint test`.

### Network inputs
None.

### Test plan
- `TestExecGit` (coverage_gaps_test.go): bin "" and "git" -> RevParse HEAD returns the sha; bad rev -> error; custom bin is kept.
- `TestHostReach`: non-empty, expected entries, fresh slice on each call.
- `TestDockerKill`: fake docker records `kill --signal TERM ard-x`; a failing docker is tolerated.
- Command: `make test` (or `go test ./internal/executor/local/...`). Edge: the existing `TestExecGitDisablesAutoGC` in misc_test.go does not call `ExecGit` by name, which is why it is flagged. Do not rely on Docker.

### Risk
Low. Tests only, in one package, no protected paths, no public interface change. The fake docker script is unix-only, hence the build tag.

### Size
S. Files touched: `internal/executor/local/coverage_gaps_test.go` (new, about 100 lines).
