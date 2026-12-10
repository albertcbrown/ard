---
role: eng-review
status: done
attempt: 1
verdict: approve
findings:
  - file: "internal/ui/view.go"
    line: 351
    severity: low
    message: |
      A claiming loop shows "now" while its tick is in reload or pause check.
      Active is only set around the work, and NextAt is zeroed at tick start. The window is brief; no action needed.
---
The change records the real timer deadline and backoff flag per loop, passes them through the snapshot and renders countdowns. It covers the countdown, wake, backoff and rate-limit cases from the issue with fake-clock tests. Approved.

## Checks
- Tests: `go test ./internal/controller ./internal/snapshot ./internal/ui` pass.
- Lint and coverage: not run separately. The new code paths are exercised by the added tests, including the table test for `countdown`.
