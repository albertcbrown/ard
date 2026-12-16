---
role: eng-review
status: done
attempt: 1
verdict: approve
---
The change deletes the unused `hasStage` helper that the lint issue reports, and nothing else. No references remain and the package builds. Approved.

## Checks
- `go build ./internal/controller/` and `go vet ./internal/controller/` pass; `grep` finds no remaining `hasStage` references.
- Lint: `make lint` ran, but its only output in the tail was a parse error in a testdata fixture (`internal/roles/testdata/docs/skips/src/_x.go`) that this change does not touch. The `unused` finding for `hasStage` is gone by construction.
- Diff coverage: skipped; the change only removes code.
