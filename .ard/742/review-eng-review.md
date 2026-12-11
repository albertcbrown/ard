---
role: eng-review
status: done
attempt: 2
verdict: approve
findings:
  - file: "internal/ui/stages_test.go"
    line: 295
    severity: low
    message: |
      TestCardAlignment still overwrites `costEnd` at W=77 with an unused value; only the W=55 comparison is checked.
      Compute the right edge only for the multi-row case.
  - file: "internal/ui/stages.go"
    line: 37
    severity: info
    message: |
      `Elapsed` and `ETA` are still filled on cards but no longer drawn. Remove them if nothing else reads them.
---
The card layout follows plan.md and the issue, and it is covered by table, alignment, selection, cost, band and golden tests. Approved. Two minor notes from the last round remain and don't block.

## Checks
- Lint: `gofmt -l internal/ui` is clean and `go vet ./internal/ui` reports nothing. `make lint` was not re-run; last round it failed on a fixture the change didn't touch.
- Tests: `go test ./internal/ui -cover` passes with 92.7% coverage.

## Previous findings
- internal/ui/stages_test.go (dead `costEnd` assignment): still present
- internal/ui/stages.go (unused ETA/Elapsed fields): still present
