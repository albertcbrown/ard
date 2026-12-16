# Plan for #1216

## Implementation

### Steps
1. `internal/executor/workspace/prepare_test.go` line 17: delete the embedded `nopGit` field from the `recGit` struct, leaving `pruned, removed int`. `recGit` already defines all four runner methods (`RevParse`, `WorktreeAdd`, `WorktreeRemove`, `WorktreePrune`), so the embedding is dead. Reason: this is the `unused` finding.
2. Leave the `nopGit` type in `internal/executor/workspace/remove_test.go` (line 143) alone. `remove_test.go:108` still uses it.
3. Run `gofmt -l internal/executor/workspace`, then `go vet ./internal/executor/workspace/`. If `recGit` no longer satisfies the Git interface, the compiler will say so. In that case, add the missing method to `recGit` instead of restoring the embedding.

### Network inputs
None.

### Test plan
- No new tests. This is a test-only cleanup.
- Run `go test ./internal/executor/workspace/...`; `TestDiscard` and the other tests in `prepare_test.go` and `remove_test.go` must still pass.
- Run `make lint test`. The `unused` finding for `nopGit` in `prepare_test.go` must be gone.
- Failure case: a compile error about a missing method means `recGit` relied on the embedding. Add that method.

### Risk
Low. The change touches one test file and no production code, protected paths, interfaces, migrations or concurrency.

### Size
S (about 1 changed line). File touched: `internal/executor/workspace/prepare_test.go`.
