---
role: eng-review
status: done
attempt: 1
verdict: approve
findings:
  - file: "internal/ui/stages.go"
    line: 348
    severity: low
    message: |
      In the 3-row band the status is not cut to fit W, so a narrow column relies on the later `fit` to cut it (with no `…`).
      The threshold uses the column's status width, so this only shows when a long status shares a column with a narrow W. Consider `Trunc(status, ...)` against the room left after ref and cost.
  - file: "internal/ui/testdata/stages-80x24-busy.golden"
    severity: info
    message: |
      The 80x24 goldens are unchanged because that size shows only the empty first stage, so the 1-row band is not shown in a golden at that size. TestStagesBands covers the bands by size, so no action is needed.
---
The change implements the four width bands, per-column field widths, cost on waiting and blocked cards, and the removal of the progress bar and ETA, as the issue asks. It is tested by table, alignment, selection and band tests plus goldens. Approved.

## Checks
- Lint: `make lint` ran `go vet ./...`. It printed only `internal/roles/testdata/docs/skips/src/_x.go:3:8: expected ')', found 'EOF'`. That file is a testdata fixture the change did not touch, so I ignored it.
- Tests: `go test ./internal/ui -cover` passes, with 92.6% statement coverage. The new `cardRows`, `colWidths` and `cardLines` paths are exercised by TestCardRows, TestCardAlignment, TestCardSelection, TestCardCost and TestStagesBands.
- I did not check `docs/proposal.md` beyond seeing that the diff touches it.
