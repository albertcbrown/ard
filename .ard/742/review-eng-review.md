---
role: eng-review
status: done
attempt: 1
verdict: approve
findings:
  - file: "internal/ui/stages_test.go"
    line: 280
    severity: low
    message: |
      TestCardAlignment computes `costEnd` for W=77 and then overwrites it with an unused value.
      The check only runs for W=55, so the W=77 branch is dead code and confusing. Compute the right edge only for the multi-row case.
  - file: "internal/ui/stages.go"
    line: 36
    severity: info
    message: |
      `stageCard.ETA` and `Elapsed` are still filled in but the new card layout no longer shows them.
      The issue's layout drops them, so this is fine. Remove the fields if nothing else reads them.
---
The change matches the issue's adaptive 1-4 row card layout, uses per-column field widths and sanitizes titles. The tests are thorough, so I approve with only minor notes.

## Checks
- Lint: `make lint` stops in `go vet ./...` on `internal/roles/testdata/docs/skips/src/_x.go` (a parse error in a fixture the change did not touch). `gofmt -l internal/ui` is clean and `go vet ./internal/ui` reports nothing.
- Tests: `go test ./internal/ui -cover` passes, 92.7% coverage. `cardRows` is exercised in all four bands by `TestCardRows` and the goldens, including hostile input and long titles.
