# Plan for #1075

## Implementation

### Steps
Pattern: the deferred rollback is a safety net. After a successful `tx.Commit()` it returns `sql.ErrTxDone`, and after a failure the original error is the one returned, so discard the rollback error explicitly. Use the same discard idiom as the plan for #1063 (`defer func() { _ = x.Close() }()`).

1. `internal/state/jobs.go` (lines 177, 396, 490, 591, 675): replace `defer tx.Rollback() //nolint:errcheck` with `defer func() { _ = tx.Rollback() }()`. This removes the directive and keeps behaviour identical. Lines 177, 396, 490, 591 and 675 are in the create, set-closeout, start-attempt, transition and set-kill-reason paths.
2. `internal/state/usage.go` (line 83): same replacement in the record-step-usage path.
3. Run `gofmt -l internal/state`, `go vet ./internal/state/...`, `go test ./internal/state/...`, then `grep -rn "nolint" internal/state` to confirm no directive remains.

#1063 edits other lines of the same two files (`rows.Close()`); the line sets do not overlap, but a rebase may be needed.

### Network inputs
None.

### Test plan
- No new tests: the change is behaviour-preserving. Existing tests in `internal/state/*_test.go` (jobs, usage) must pass with `go test ./internal/state/...`, then `make lint test`.
- Edge case: commit paths still succeed (rollback after commit is a no-op).
- Failure case: if the scanner still lists a finding, grep for remaining `nolint` in `internal/state`.

### Risk
Low. Mechanical change in one package, with no public interface, migration, security or concurrency change, and no protected paths.

### Size
S (6 changed lines). Files: internal/state/jobs.go, internal/state/usage.go.
