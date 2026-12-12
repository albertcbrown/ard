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
      Intake cards are assigned with `append(scanCards, triageCards...)` onto cols[stIntake].Cards, which would drop any card another loop had appended there.
      Nothing does today (queuedStageOf only returns Work or Review), so this is not a bug. A comment or appending to the existing slice would guard against it.
---
The Intake split, new column order, `n` handling, narrow strip, docs and regenerated goldens match plan.md and the issue, and the new tests cover placement, heights, navigation, order and run-now. Approved; only the earlier low finding remains.

## Checks
- Lint: `make lint` (go vet) shows only the known parse error in the `internal/roles/testdata/docs/skips/src/_x.go` fixture, which the change does not touch.
- Tests: `go build ./...` and `go test ./internal/ui` pass.
- Diff coverage: not re-run; the added functions (intakeHeights, stageRunNow, scanBox, triageBox, narrow strip, card placement) are each exercised by the new tests.

## Previous findings
- internal/ui/stages.go (low, Intake cards assigned with `=`): still present, now at line 259. It is non-blocking.
