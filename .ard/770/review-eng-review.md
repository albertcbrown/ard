---
role: eng-review
status: done
attempt: 1
verdict: approve
findings:
  - file: "internal/ui/dashfocus.go"
    line: 96
    severity: info
    message: |
      When every control is wired, the five-key cap drops `a approve` (and `h human` on the Next tick box with `n run now`) from the footer.
      This matches the "top 4-5 keys" ask, and the full list stays under `?`. No action needed.
---
The Dashboard has its own help (`dashHelp`) and footer (`dashFooter`). Table tests check that every listed key has an effect and every working key is listed. The goldens and `docs/proposal.md` are updated, and the change matches the issue and plan.md. Approved.

## Checks
- Lint: `go vet ./internal/ui` and `gofmt -l internal/ui` print nothing. I did not re-run `make lint`. The previous round's run reported only a parse error in an untouched fixture.
- Tests: `go test ./internal/ui` passes, including `TestDashKeyConsistency`, `TestDashFooterWidths` and `TestDashHelpGolden`.
- Diff coverage: not measured. The new functions `dashHelp` and `dashFooter` are executed by the new tests and the regenerated golden tests.

## Previous findings
- internal/ui/dashfocus.go (info, five-key footer cap): still present. It is intended and needs no action.
