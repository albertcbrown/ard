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
      This is intended by the "top 4-5 keys" ask, and the full list stays under `?`. No action needed.
---
The Dashboard now has its own help (`dashHelp`) and footer (`dashFooter`). A table test checks every listed key has an effect and every working key is listed. Goldens and `docs/proposal.md` are updated, and the change matches the issue.

## Checks
- Lint: `make lint` printed only a parse error in `internal/roles/testdata/docs/skips/src/_x.go`, a fixture the change did not touch. Nothing was reported on changed files.
- Tests: `go test ./internal/ui` passes, including the new `TestDashKeyConsistency`, `TestDashFooterWidths` and `TestDashHelpGolden`.
- Diff coverage: not measured. The new functions `dashHelp` and `dashFooter` are executed by the new tests and by the regenerated golden tests.
