---
role: eng-review
status: done
attempt: 1
verdict: approve
---
The change replaces the `//nolint:errcheck` directive on the deferred `tx.Rollback()` with an explicit `_ =` discard. Behaviour is unchanged, and this is what the issue asks for. Approved.

## Checks
- `go build` and `go vet` on `./internal/state/scannerdb/` pass.
- `make lint` failed with a parse error in `internal/roles/testdata/docs/skips/src/_x.go`, a file the change does not touch. The result for the changed file is therefore unknown.
- Diff coverage: skipped. The change swaps one deferred call for an equivalent one and adds no new logic.
