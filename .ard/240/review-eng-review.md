---
role: eng-review
status: done
attempt: 1
verdict: changes
findings:
  - file: "internal/servecmd/limitsnotify.go"
    line: 16
    severity: high
    blocking: true
    message: |
      When the limits book cannot be opened, lazyGate reports "not denied", so Tick posts a spurious resume comment for any open episode.
      plan.md step 7 says the loop logs and skips the tick when the book fails to open. Instead the resume comment and event are written, and the next tick, once the book is back, posts a second pause for what is really still one episode. That breaks "exactly one pause and one resume per episode".
      Fix: let the Gate return an availability error (or an ok flag) and have Tick return early without touching events or comments. Add a test with an unavailable gate and an open episode.
  - file: "internal/limits/notify/notify.go"
    line: 149
    severity: medium
    blocking: true
    message: |
      A denial with a different episode than the open one is only logged, so the new episode never gets a pause comment.
      This happens when a window rolls over while still above threshold, or when the first denying window changes (5-hour clears, weekly still denies), or after a missed tick or restart. The resume that eventually comes names the old episode, and the new one was never announced. plan.md says a pause is posted whenever "no open episode matches".
      Also, a same-episode change of Reason (stop-workers to stop-all) hits the Debug-only `case denied` at line 151, so `limits.escalated` is not logged for the escalation the plan names.
      Fix: for a different episode, close the old one (resume) and post the new pause, or at least post the pause. Compare Reason or threshold inside one episode for the escalated log. Add tests for both.
  - file: "internal/servecmd/limitsnotify.go"
    line: 48
    severity: medium
    blocking: true
    message: |
      The fallback policy before config loads has a nil WeeklyByDay, and Gate indexes `p.WeeklyByDay[day-1]` (internal/limits/policy.go:122), so a stored weekly reading would panic the tick.
      Fix: fill WeeklyByDay with seven 101 values, or skip the tick when the config is not loaded.
  - file: "internal/limits/summary.go"
    line: 14
    severity: low
    message: |
      The episode format is `<window>:<unix>`, but plan.md specifies `<window>@<unix>`. Markers and events written now will be fixed by this choice, so pick one deliberately and update the plan or the code.
---
Changes are needed. An unavailable limits book makes the loop post a false resume comment, a new episode while another is open gets no pause comment, and the fallback policy can panic. The rest follows plan.md and is well tested.

## Checks
- Lint: `make lint` ran. It printed dependency downloads and one parse error in `internal/roles/testdata/docs/skips/src/_x.go`, a testdata file this change does not touch. Nothing was reported on the changed files.
- Diff coverage: `go test -cover ./internal/limits/... ./internal/agentjob ./internal/servecmd ./internal/state` passed. Coverage: limits 94.6%, notify 91.6%, agentjob 90.6%. The lazyGate unavailable-book path is not tested.
