---
role: eng-review
status: done
attempt: 1
verdict: approve
---
The change replaces the six `//nolint:errcheck` rollback defers in internal/state/jobs.go and usage.go with `defer func() { _ = tx.Rollback() }()`. This is behaviour-neutral and matches the issue. Approved.

The `//nolint` directives that remain under internal/state are in scannerdb/findings.go:229 and sqlitex/migrate.go:124. They are in subpackages, not in the `nolint:internal/state` group this issue covers.

## Checks
- `go build` and `go vet ./internal/state/`: clean.
- `make lint`: reports `internal/roles/testdata/docs/skips/src/_x.go:3:8: expected ')', found 'EOF'`. That file is a testdata fixture the change did not touch, so I ignored it. Nothing was reported on the changed files.
- Diff coverage: skipped. The change swaps the form of a deferred call and adds no new logic or branches.
