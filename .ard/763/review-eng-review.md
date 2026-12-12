---
role: eng-review
status: done
attempt: 1
verdict: approve
findings:
  - file: "internal/ui/view.go"
    line: 210
    severity: low
    message: |
      The footer shows "n run now" whenever the Intake column is focused, even when it has no cards, where n does nothing (stageRunNow returns nil).
      Gate it on a selected card existing.
  - file: "internal/ui/stages.go"
    line: 304
    severity: low
    message: |
      n on a Triage card wakes the loop at once, while n on a Scanners card asks for confirmation. This matches the issue, but the Triage wake path is not tested at the confirm step. Optional.
---
The change splits Intake into Scanners over Triage, puts Waiting on you first, and adds cross-section navigation and `n` handling, matching the issue and plan. The tests pass and cover the main logic. The only findings are two small ones.

## Checks
- Lint: not re-run this round; the previous round's `make lint` showed only a pre-existing parse error in an untouched testdata file.
- Tests: `go test ./internal/ui/` passes.
- Diff coverage: `go test -cover` on `internal/ui`. The new functions in stages.go are 87-100% covered (stageRunNow 91.7%, buildStages 91.6%, narrowStages 87.5%). The remaining gaps are small branches.

## Previous findings
- internal/ui/view.go (footer shows n with no cards): still present, low
- internal/ui/stages.go (Triage n untested at confirm step): still present, low
