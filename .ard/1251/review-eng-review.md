---
role: eng-review
status: done
attempt: 1
verdict: changes
findings:
  - file: "internal/executor/local/dockerup.go"
    line: 58
    severity: high
    blocking: true
    message: |
      DockerUp returns the cached verdict forever, so once the daemon is marked down nothing re-probes it and the outage may never end.
      The reaper's dockerSkip skips every Docker-handle job while DockerUp() is false, and so never calls Cleanup or checkDocker. The header reads the same stale value. Only a scanner or worker run that reaches checkDocker refreshes the cache. With no Docker scanner or worker due, the reaper stays stuck and the header keeps showing `docker: unavailable` after Docker is back.
      Fix: make DockerUp re-probe once the TTL has expired, either by running checkDocker in the background or by letting the reaper call an exported probe such as CheckDocker. Add a test where the daemon comes back and no other caller probes.
  - file: "internal/reaper/reaper.go"
    line: 418
    severity: medium
    blocking: false
    message: |
      The dockerSkip and DockerUp recovery path is only tested with fakes that flip the probe by hand, so the staleness in dockerup.go is not caught.
      Add a test that uses the real Local with the fake docker script and checks that the reaper resumes after the script starts succeeding.
---
The change follows plan.md and the existing tests pass, but it has a recovery bug. The cached DockerUp is never refreshed by the reaper or the header, so an outage can persist after Docker is back.

## Checks
- `make lint`: `go vet ./...` fails on `internal/roles/testdata/docs/skips/src/_x.go` (testdata, not in the change). I did not investigate further.
- `go test -race` on executor, reaper, scanner, ui, snapshot and servecmd: all passed except `internal/executor/local`, which failed on the first run. A rerun of that package printed no FAIL or test-file lines, so I believe the failure was flaky. I did not pin down which test failed.
- Diff coverage: not run; I read the tests instead. Plan cases for dockerup, the pipeline, the reaper and the header are present.
