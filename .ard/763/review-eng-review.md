---
role: eng-review
status: done
attempt: 1
verdict: approve
findings:
  - file: "internal/ui/stages.go"
    line: 305
    severity: low
    message: |
      stageRunNow rebuilds the whole stage model with buildStages on each `n` press.
      It is cheap and correct, but it could reuse the model the render path already built.
      The path where a Scanners card has an empty Scanner name is not tested. No action needed.
---
The change matches plan.md and the issue. Columns now run You, Intake (Scanners over Triage), Work, Review, Merge · CI, Done. Placement, heights, j/k across sections, the narrow strip and `n` are all implemented and tested. I found no blocking problems.

## Checks
- Lint: `make lint` printed only an `expected ')', found 'EOF'` message for `internal/roles/testdata/docs/skips/src/_x.go`. That file is a test fixture the change did not touch. `gofmt -l internal/ui` and `go vet ./internal/ui/` are clean.
- Tests: `go test ./internal/ui/` passes, with 92.8% package coverage.
- Diff coverage: `stageRunNow` is 91.7%, `narrowStages` 87.5% and `buildStages` 91.6%. All the new functions are exercised, including `intakeHeights`, the section boxes and the placement code. The few uncovered lines are minor guard branches.
