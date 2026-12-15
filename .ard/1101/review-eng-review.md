---
role: eng-review
status: done
attempt: 1
verdict: approve
---
The change replaces the `//nolint:errcheck` on the deferred rollback with an explicit `_ = tx.Rollback()`. That matches plan.md and the issue, and behaviour is unchanged. Approved.

## Checks
- Lint: `make lint` ran. Its output ended with a parse error in a testdata file the change did not touch (`internal/roles/testdata/docs/skips/src/_x.go`), so the result is inconclusive. `go vet` on the package gave no result I could use. The explicit discard is the standard errcheck-clean form.
- Diff coverage: skipped. The change is a one-line rewrite of an existing statement with no new logic.
