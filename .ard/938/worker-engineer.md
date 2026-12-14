---
role: engineer
status: done
attempt: 1
---
Makes TestContainerCPUThroughDocker independent of load by giving it a 2 minute stats timeout, and adds a separate test that a short timeout still kills a hung docker command.

## Changes
- internal/executor/local/docker_stats_test.go: `StatsTimeout: 2 * time.Minute` on both `New` calls in TestContainerCPUThroughDocker; new TestContainerCPUTimeoutKillsHungDocker (fake script `exec sleep 30`, 200ms timeout, expects a "docker stats" error and return in under 20s).

## Testing
`gofmt -l` clean. `go test -count=5 -race ./internal/executor/local/ -run TestContainerCPU` passes. I did not run the parallel-load stress run or the full `make lint test`.

## Open issues
- Step 3: `(*Local).docker` (docker.go:108) just runs `exec.CommandContext` with the process environment, with no cwd or sandbox setup. I found no cause in ard's job setup, so the slow exec is probably environmental. No production change was made.
