---
role: eng-review
status: done
attempt: 1
verdict: approve
---
The change only discards the unchecked errors from the eight errcheck findings in the issue, using explicit `_ =` assignments. Behaviour is unchanged and every reported site is covered. Approved.

## Checks
- Lint: `make lint` could not complete here. It stopped on a parse error in `internal/roles/testdata/docs/skips/src/_x.go`, a testdata file this change does not touch. `go build` and `go vet` on `./internal/controller` were clean.
- Diff coverage: skipped. The change adds no new logic, only error discards.
