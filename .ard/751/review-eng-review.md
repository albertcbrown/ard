---
role: eng-review
status: done
attempt: 1
verdict: approve
findings:
  - file: "internal/ui/dashboard_jobs.go"
    line: 186
    severity: low
    blocking: false
    message: |
      The jobs column bang-splitting relies on `strings.TrimSuffix(cell, bang)` matching the text built in `build`; the two places must stay in sync. Consider storing the base text and the failure count separately in `jobsColumn`.
---
The change implements the per-role Jobs table with session, 24h, 7d and 30d spend and session job counts, as the issue asks. The snapshot source, the focus and enter handling, the docs and the tests all match it. Approved.

## Checks
- `go build ./...` compiles. `go vet` reports only a parse error in `internal/roles/testdata/docs/skips/src/_x.go`. That file is a fixture the change did not touch.
- `go test ./internal/ui ./internal/snapshot -cover` passes. Coverage is 92.7% for ui and 92.9% for snapshot. New tests cover the width bands, the row content, the title count, the enter behaviour on the Jobs box and the session job counts. The goldens were regenerated.
- `make lint` printed only the vet fixture error above. I did not run a separate diff-coverage report.
