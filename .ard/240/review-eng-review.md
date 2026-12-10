---
role: eng-review
status: done
attempt: 1
verdict: approve
findings:
  - file: "internal/limits/summary.go"
    line: 14
    severity: low
    message: |
      The episode format is `<window>:<unix>`, but plan.md step 5 says `<window>@<unix>`.
      The code and its tests agree with each other. Markers and events written from now on fix the choice, so update plan.md or the code on purpose.
---
The three blocking findings of the previous round are fixed: an unavailable book now skips the tick, a new episode closes the old one and posts its own pause, and the fallback policy fills WeeklyByDay. The change follows plan.md and is well tested. Approved, with one low note on the episode format.

## Checks
- Lint: `make lint` was run last round. It showed only a parse error in an untouched testdata file (`internal/roles/testdata/docs/skips/src/_x.go`). This round, `go vet` on `internal/limits/...` and `internal/servecmd` reported nothing, and `gofmt -l` flagged only that same untouched file.
- Diff coverage: `go test -cover ./internal/limits/... ./internal/agentjob ./internal/servecmd ./internal/state` passed. Coverage: limits 94.6%, notify 89.4%, agentjob 90.6%, servecmd 79.4%, state 84.0%.

## Previous findings
- internal/servecmd/limitsnotify.go (spurious resume when the book is unavailable): resolved. `Ready()` makes Tick return early, and `TestUnavailableGateChangesNothing` covers it.
- internal/limits/notify/notify.go (new episode never announced; escalation not logged): resolved. A different episode closes the old one and posts a new pause, and `limits.escalated` is logged on a Reason change, with tests.
- internal/servecmd/limitsnotify.go (nil WeeklyByDay in fallback policy): resolved. The fallback policy fills seven 101 values.
- internal/limits/summary.go (episode format `:` vs plan `@`): still present, low and non-blocking.
