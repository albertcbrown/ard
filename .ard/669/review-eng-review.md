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
      Sources.Title is still never set in production, so RunningJob.Title is always empty.
      Wire a title lookup here (or in the UI slice) and add a test that Title reaches RunningJob.
  - file: "internal/state/jobs.go"
    line: 753
    severity: medium
    blocking: false
    message: |
      RoleDurations excludes limit_stop jobs, but TestRoleDurations still has no limit-stopped job, so the filter can be removed without a test failing.
      Add such a case; the ended_at > 0 and negative-clamp paths are also untested.
  - file: "internal/snapshot/eta.go"
    line: 144
    severity: low
    blocking: false
    message: |
      ResumeAt assumes every cap in CappedNow is a daily cap (resume at dayFrom+24h). Add a comment saying so.
---
The change adds period spend, live job cost, medians and ETAs as planned, with fake-clock and real-store tests, and tests pass. Approved. The three earlier non-blocking findings remain open.

## Checks
- Lint: no repository lint entry point was run this round. `gofmt -l` and `go vet` on the changed packages were clean.
- Tests with coverage: `go test -cover` passes on snapshot (92.3%), state (83.8%), ui (88.4%) and servecmd (82.4%). I did not run line-level diff coverage.

## Previous findings
- internal/servecmd/snapshot.go (Title never wired): still present.
- internal/state/jobs.go (limit_stop filter untested): still present.
- internal/snapshot/eta.go (cap resume comment): still present.
