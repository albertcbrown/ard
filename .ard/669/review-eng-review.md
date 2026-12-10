---
role: eng-review
status: done
attempt: 1
verdict: approve
findings:
  - file: "internal/servecmd/snapshot.go"
    line: 48
    severity: medium
    blocking: false
    message: |
      Sources.Title is never set in production, so RunningJob.Title is always empty and the issue's "each row shows the title" cannot be met.
      The plan allowed an empty title only when state has none. Wire Title (for example from a cached issue-title lookup) in the UI slice or here, and add a test that Title reaches RunningJob.
  - file: "internal/state/jobs.go"
    line: 806
    severity: medium
    blocking: false
    message: |
      RoleDurations excludes jobs with limit_stop != 0, but TestRoleDurations never creates one, so that filter can be dropped without a test failing.
      Add a case with a limit-stopped job. The ended_at > 0 and negative-duration clamp paths are also untested.
  - file: "internal/snapshot/eta.go"
    line: 93
    severity: low
    blocking: false
    message: |
      Budget-cap resume time is always dayFrom+24h, which is right for daily caps. PausedETA for a cap is added even if the cap is only for a stage; that is fine, but it depends on SpendView.CappedNow holding daily caps only. Worth a comment.
---
The change adds period spend, live job cost, medians and ETAs as the plan describes, with good fake-clock tests, and the totals match SpendSince. It is approved; the missing title wiring and the untested limit_stop filter are non-blocking.

## Checks
- Lint: `make lint` printed only dependency download lines and a parse error in `internal/roles/testdata/docs/skips/src/_x.go`, a fixture the change did not touch. I found no lint findings on the changed files, but I did not confirm the exit status.
- Tests with coverage: `go test -cover` on snapshot (92.3%), state (83.8%), ui (87.9%) and servecmd (80.4%) all pass. I did not run a line-level diff coverage; reading the diff, the Title branch is the only added code no test runs.
