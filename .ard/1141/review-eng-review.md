---
role: eng-review
status: done
attempt: 1
verdict: approve
---
The change replaces two struct literals with type conversions, which fixes the S1016 finding. Behaviour is unchanged, and the added comment records the field-parity requirement. Approved.

## Checks
- Lint: `golangci-lint run ./internal/config/...` reports 0 issues.
- Tests: `go test ./internal/config/` passes.
- Diff coverage: skipped. The change is a refactor, and existing render tests cover the converted lines. The compiler enforces that the two structs have identical fields.
