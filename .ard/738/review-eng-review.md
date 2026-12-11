---
role: eng-review
status: done
attempt: 1
verdict: approve
findings:
  - file: "internal/ui/dashboard.go"
    line: 381
    severity: medium
    blocking: false
    message: |
      The dashboard "ETA all clear" overdue selection (the loop picking the earliest PastMedianAt among jobs whose ETA equals the latest) has no test.
      Add a test with a running job past its median, and one where a queued ETA is later than the overdue job, so the row shows a countdown and not "overdue".
---
The change adds a shared `remaining` formatter and live countdowns in all four places the issue names. Overdue is exposed through `PastMedianAt` in the snapshot, and the `~?` and `n/a` cases are unchanged. Approved; the only gap is one untested dashboard branch.

## Checks
- Lint: `make lint` was not completed. The first combined run timed out while it downloaded dependencies.
- Tests: `go test ./internal/ui ./internal/snapshot` passes. Both results were cached.
- Diff coverage: not measured. By inspection, the formatter, `etaRemaining`, `etaText` and `RunningETA` overdue are tested. The dashboard overdue aggregation is not (see the finding).
