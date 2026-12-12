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
The change matches plan.md and the issue: the column order is You, Intake (Scanners over Triage), Work, Review, Merge · CI and Done. Placement, heights, j/k across sections, the narrow strip, the footer and `n` are implemented and tested. I found no blocking problems.

## Checks
- Lint: `gofmt -l internal/ui` and `go vet ./internal/ui/` are clean. I did not re-run `make lint`; last round it reported only a parse error in an untouched test fixture.
- Tests: `go test -cover ./internal/ui/` passes, with 92.8% coverage.
- Diff coverage: `stageRunNow` 91.7%, `narrowStages` 87.5%, `buildStages` 91.6%, and `intakeHeights`, `intakeSel` and `sectionLines` 100%. The uncovered lines are small guard branches.

## Previous findings
- internal/ui/stages.go (stageRunNow rebuilds the stage model, low): still present. It is not blocking and needs no action.
