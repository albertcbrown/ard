# Plan for #938

## Implementation

### Steps
1. `internal/executor/local/docker_stats_test.go`, `TestContainerCPUThroughDocker`: pass `StatsTimeout: 2 * time.Minute` in the `Options` of both `New` calls (the fake-script one and the `/bin/false` one). Add the `time` import. Reason: the default 5s deadline in `ContainerCPU` (`docker.go:186`) kills the script under load; `Options.StatsTimeout` already exists (`local.go:38`, default at `local.go:125`).
2. Same file, new `TestContainerCPUTimeoutKillsHungDocker`: write a fake `docker` script that runs `exec sleep 30`, build `New(Options{Root: t.TempDir(), DockerBin: bin, StatsTimeout: 200 * time.Millisecond})`, call `ContainerCPU` with `[]string{"x"}`. Expect a non-nil error containing "docker stats" and that the call returns in well under 30s (assert < 20s, not a tight bound, so it is not load-sensitive). Reason: keeps the production timeout behaviour tested. Using `exec` ensures the kill hits sleep itself, so no orphaned child holds the stdout pipe. Check how `l.docker` captures output (`docker.go`); if it uses `CombinedOutput` an orphaned child could block, hence `exec`.
3. Investigate the cause in ard's job setup: read `(*Local).docker` in `internal/executor/local/docker.go` for anything slowing exec (env, cwd, sandbox). Only the test is expected to change; if a real cause is found in job setup, make a small fix or note it in a follow-up issue rather than expanding this change.
4. Run `go test -count=20 -race ./internal/executor/local/ -run 'TestContainerCPU'` while `go test ./...` runs in parallel, then `make lint test`.

### Network inputs
None.

### Test plan
- `TestContainerCPUThroughDocker` (existing, file `docker_stats_test.go`): fake script prints `ard-A 25.50%`; expect 25.5, args start with `stats --no-stream`, nil names returns nil,nil, `/bin/false` returns an error. Must now pass under load with the 2 minute timeout.
- `TestContainerCPUTimeoutKillsHungDocker` (new, same file): hung script, 200ms StatsTimeout, expect error and prompt return.
- Command: `make lint test`; stress: `go test -count=20 -race ./internal/executor/local/ -run TestContainerCPU`.
- Edge: the timeout test must not depend on a tight upper bound.

### Risk
Low. Test-only change, no protected paths, no public interface, no migrations or security-sensitive code. Small chance step 3 finds a production cause.

### Size
S. Files: `internal/executor/local/docker_stats_test.go`.
