---
role: eng-review
status: done
attempt: 1
verdict: approve
---
The change applies De Morgan's law to one condition in a test (QF1001). The new condition, `!A || (!B && !C)`, is logically equivalent to the old `!A || !(B || C)`. Approved.

## Checks
- `go test ./internal/timefmt/` passes.
- Lint: `staticcheck ./internal/timefmt/` could not run. The installed binary fails with an export data version error (it was built with an older Go toolchain than the one installed). I did not substitute another linter, because the edit is a trivially equivalent boolean rewrite.
- Diff coverage: not needed. The changed line is in a test that already runs.
