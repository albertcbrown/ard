---
role: eng-review
status: done
attempt: 1
verdict: approve
findings:
  - file: "internal/ui/dashboard_jobs.go"
    line: 202
    severity: low
    blocking: false
    message: |
      The jobs column splits the failure marker with `strings.TrimSuffix(cell, bang)`, which must match the text built in `build`. Store the base text and the failure count separately in `jobsColumn` so the two cannot drift.
---
The per-role Jobs table, the session job counts and the Jobs focus and enter handling match the issue and are covered by new tests. Approved; the one low finding from the previous round remains and does not block.

## Checks
- `go test ./internal/ui ./internal/snapshot` passes.
- Lint and a separate diff-coverage run were not repeated this round. The new tests exercise the bands, content, fold, title count and snapshot error path.

## Previous findings
- internal/ui/dashboard_jobs.go (jobs column TrimSuffix coupling): still present, now at line 202.
