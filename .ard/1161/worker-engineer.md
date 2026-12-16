---
role: engineer
status: done
attempt: 1
---
Adds unit tests so the two helpers the missing-tests scanner flagged in the local executor package are exercised. No production code changes.

## Changes
- `internal/executor/local/docker_running_test.go`: `TestDockerRunning` (running, stopped, error, garbage output, plus argv check) using a script-based docker stand-in, and `TestStatusOrphanedDockerContainer` (Orphaned/alive vs Gone) covering the caller in `Status`. The helper is named `inspectDocker` to avoid clashing with an existing `fakeDocker`.
- `internal/executor/local/logs_tail_test.go`: `TestLogsTailLines` (tail 2 of 5, tail larger than file, missing file errors), which runs `bytesReader` through `Local.Logs`.

## Testing
Ran `go vet` and `go test -cover` on `internal/executor/local`: pass. Per-function coverage of `dockerRunning` and `bytesReader` is now 100%. Did not run `make lint test`.

## Open issues
None.
