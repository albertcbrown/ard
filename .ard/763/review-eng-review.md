---
role: eng-review
status: done
attempt: 1
verdict: approve
findings:
  - file: "internal/ui/stages.go"
    line: 259
    severity: low
    message: |
      Intake cards are assigned with `=`, which would drop any card another loop appended to cols[stIntake].Cards.
      Today nothing does (queuedStageOf only returns Work or Review), so this is not a bug. If queuedStageOf ever
      returns stIntake, queued cards will vanish silently. Appending, or a comment saying so, would guard against that.
---
The change matches plan.md and the issue: Intake is split into Scanners over Triage, Waiting on you comes first, j/k crosses sections, and `n` is wired up. I found no blocking problems, and the plan's named tests exist and pass. Approved.

## Checks
- Lint: `make lint` exits 0 with `go vet` and the format check clean. The one message, a parse error in `internal/roles/testdata/docs/skips/src/_x.go`, is a deliberate fixture the change does not touch.
- `gofmt -l internal/ui` is clean.
- Tests and diff coverage: `go test ./internal/ui -coverprofile` passes, with 92.6% package coverage. The new functions are covered: intakeHeights, intakeSel, scanBox, triageBox, stageRunNow (91.7%) and narrowStages (87.5%). The uncovered lines are small branches.
