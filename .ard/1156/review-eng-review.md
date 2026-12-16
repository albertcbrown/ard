---
role: eng-review
status: done
attempt: 1
verdict: approve
---
The change adds only the two tests plan.md asked for, with every listed case, and no production code changes. The new tests pass. Approved.

## Checks
- `go test ./internal/committer/ -run 'TestSecretShaped|TestReadSrcGuardReason' -cover`: passes.
- `go vet ./internal/committer/`: clean.
- `make lint`: reported only `internal/roles/testdata/docs/skips/src/_x.go:3:8: expected ')', found 'EOF'`. That file is not in this change, so I ignored it.
- Diff coverage: the change adds only test code, so there are no production lines to cover.
