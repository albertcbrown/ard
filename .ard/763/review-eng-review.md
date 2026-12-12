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
      Consider gating on a selected card existing.
  - file: "internal/ui/stages.go"
    line: 304
    severity: low
    message: |
      n on a Triage card wakes the loop at once, while n on a Scanners card asks for confirmation. This matches the issue text, but the asymmetry is untested at the confirm step for Triage. Optional.
---
The change splits Intake into Scanners over Triage, puts Waiting on you first, adds cross-section j/k and n handling, and updates the docs and goldens as the issue asks. The new tests cover placement, heights, navigation, column order and run-now, and they pass. The two findings are small.

## Checks
- Lint: `make lint` runs `go vet ./...`. Its only error is a parse failure in `internal/roles/testdata/docs/skips/src/_x.go`, which this change did not touch. It reports nothing on the changed files.
- Tests: `go test ./internal/ui/` passes.
- Diff coverage: not measured with a profile. The new tests exercise intakeHeights, placement, navigation and stageRunNow.
