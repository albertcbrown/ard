---
role: eng-review
status: done
attempt: 1
verdict: approve
---
The change adds the three doc comments the issue lists, with the exact wording plan.md gives. No code changes, and each comment starts with the declared name. Approved.

## Checks
- Lint: `make lint` printed one error, `internal/roles/testdata/docs/skips/src/_x.go:3:8: expected ')', found 'EOF'`. That file is deliberately malformed test data this change doesn't touch, so I ignored it. Nothing was reported on `errors.go` or `types.go`.
- Diff coverage: skipped; the change adds only comments and no executable lines.
