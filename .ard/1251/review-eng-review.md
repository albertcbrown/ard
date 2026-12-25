---
role: eng-review
status: done
attempt: 1
verdict: approve
findings:
  - file: "internal/executor/local/outside_test.go"
    severity: info
    message: |
      TestOutsideWriteFailsJob has a data race under `go test -race` (a bytes.Buffer read at line 86 while the job goroutine writes it).
      The change does not touch this file, so it is not part of this PR. It is probably the flake seen in the previous round. It deserves its own issue.
---
The previous blocking finding is fixed: `DockerUp` now starts a background re-probe once the cached verdict is older than 30 s, and `TestDockerUpRecovers` covers recovery with the real `Local` and a fake docker script. The change matches plan.md and the issue, and I found no new blocking problems.

## Checks
- `go vet` on the executor, reaper and scanner packages: clean. I did not run `make lint`, since the previous round showed it fails on testdata that this change does not touch.
- `go test -race -count=1` on executor, reaper, scanner, ui, snapshot and servecmd: all pass except `internal/executor/local`. There the only failure is `TestOutsideWriteFailsJob`, a race in a file the change does not touch (see the info finding). The new dockerup tests pass.
- Diff coverage: not measured; I read the tests instead. They cover `checkDocker`, the `ensureImage` daemon-down and build-tail paths, cleanup, `DockerUp` recovery, the reaper outage and recovery logs, the scanner once-per-outage skip and the header.

## Previous findings
- internal/executor/local/dockerup.go (DockerUp cached verdict never re-probed): resolved
- internal/reaper/reaper.go (no test with the real Local): resolved, by `TestDockerUpRecovers` in dockerup_test.go
