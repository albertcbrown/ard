---
role: eng-review
status: done
attempt: 1
verdict: approve
findings:
  - file: "internal/triage/doc.go"
    line: 10
    severity: low
    message: |
      The package doc paragraph "re-read the issue live and run the admission gate..." is pasted twice (lines 8-9 and 10-11).
      Delete one copy.
  - file: "internal/triage/candidates.go"
    line: 277
    severity: info
    message: |
      The doc comment line is now much longer than its neighbours after the edit; rewrap it. Cosmetic only.
---
The change follows the plan: candidates decide from the mirror with no Reader call, unknown blockers hold the issue, and the live re-read and admission gate run in the claimed job with claim_dropped logging. The tests cover the plan's cases. Only a duplicated doc paragraph needs tidying.

## Checks
- Lint: no `make lint` was run; I used `go build ./...`, `go vet` on the changed packages and `gofmt -l`. Build and vet are clean. gofmt flags only `internal/roles/testdata/docs/skips/src/_x.go`, which the change does not touch.
- Tests: `go test ./internal/triage/ ./internal/servecmd/` passes.
- Diff coverage: no coverage profile was run. The new tests exercise the admit and reread paths (drop reasons, not_found, read error, edited body) and the no-Reader-call tick.
