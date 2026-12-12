---
role: eng-review
status: done
attempt: 1
verdict: approve
findings:
  - file: "internal/ui/stages_test.go"
    line: 505
    severity: low
    message: |
      The placement test builds its labels with `fmt.Sprintf("%d/%d/%s", cd.Issue, 0, cd.Worker)`, and the constant 0 adds nothing.
      Drop the middle field. The card list would then read like the want list.
  - file: "internal/ui/stages.go"
    line: 723
    severity: low
    message: |
      The narrow layout (`narrowStages`, the Scanners/Triage strip entries and `scanBox`/`triageBox` picked by focus) is only tested for the strip text.
      Add a test that j past the last Scanners card switches the drawn box to Triage at width 80, since that path is new.
---
The change matches the issue and plan. Intake is split into Scanners over Triage, Waiting on you comes first, and navigation, `n`, footer and the proposal doc are updated. The new tests pass and only low-severity nits remain.

## Checks
- Lint: `make lint` fails on `internal/roles/testdata/docs/skips/src/_x.go:3:8: expected ')', found 'EOF'`. That file is test data the change does not touch, so I did not count it. No problems were reported for the changed files.
- Tests: `go test ./internal/ui/ -cover` passes with 92.5% statement coverage. The new `intakeHeights`, `stageRunNow`, `sectionBox` and the Intake placement code are all exercised.
- Not checked: the 200x60 idle golden does not exist in the repo, so there was nothing to regenerate for it.
