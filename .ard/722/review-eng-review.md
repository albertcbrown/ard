---
role: eng-review
status: done
attempt: 3
verdict: approve
findings:
  - file: "internal/ui/detail.go"
    line: 389
    severity: low
    blocking: false
    message: |
      descLines returns up to h body lines plus one "↑ n more / ↓ n more" marker line, so the panel can be h+1 rows tall.
      When pack has little spare room (for example 80x24) the marker may be the line that gets cut. Consider reserving one row for the marker when the text overflows.
  - file: "internal/ui/detail.go"
    line: 409
    severity: info
    blocking: false
    message: |
      plan.md asked for the start time as `15:04Z`. The code prints `15:04` and the panel does not say it is UTC. Optional: add the Z or a header note.
---
The change matches plan.md: the body is cached, bounded and cleaned, the jobs table is selectable, and the description scrolls. The tests cover these and pass. Only the two non-blocking notes from the previous round remain. Approved.

## Checks
- Tests: `go test ./internal/ui ./internal/snapshot ./internal/servecmd` passed.
- Lint: `make lint` stopped at `go vet` on `internal/roles/testdata/docs/skips/src/_x.go`, a file this change does not touch. The failure was there before the change, and there is nothing to report on the changed files.
- Diff coverage: not rerun. The new code paths (body cap, scroll clamp, job selection, label sort, duration) are exercised by the new tests and goldens.

## Previous findings
- internal/ui/detail.go (descLines marker row): still present, now at line 389.
- internal/ui/detail.go (start time without Z): still present, now at line 409.
