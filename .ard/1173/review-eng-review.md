---
role: eng-review
status: done
attempt: 1
verdict: approve
findings:
  - file: "internal/triage/loop.go"
    line: 188
    severity: medium
    message: |
      The `Inflight.Go` error path of `goOnce` (key freed at once, `triage.off_tick_not_started` logged) has no test.
      plan.md's test plan names this edge ("Inflight stopping (ErrStopping) frees the in-flight key"). Coverage shows goOnce at 88%.
      Add a test that starts an Inflight already stopping, ticks, and checks that a later tick can start the work.
  - file: "internal/triage/inputs.go"
    line: 111
    severity: low
    message: |
      plan.md asked for a mainLookup TTL test that an error is not cached. The updated tests cover the TTL and the drop on wait, but none makes MainSHA fail and then checks the next call retries.
      The code is correct (the error returns before the cache is written); a small test would pin it.
---
The change matches plan.md and the issue: the sweep and gate run as de-duplicated off-tick `Inflight` goroutines with a live re-read, the tick timeout is 30s, and the proposal is updated. Two small test gaps remain and neither blocks.

## Checks
- `go test -race -count=1 ./internal/triage`: pass.
- Diff coverage (`go test -coverprofile`): sweep 100%, intakeIssue 92%, fanIn 92%, mainLookup 93%, goOnce 88%. The uncovered part of goOnce is the `Inflight.Go` error path.
- Lint: `make lint` was not run. The worker reports that `go vet ./...` hits a parse error in an untouched testdata file, so I did not repeat it.
- Repo-lock audit: no code change. I did not independently re-audit `wtlock` and `gitx`; I rely on the worker's report.
