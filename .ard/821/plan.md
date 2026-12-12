# Plan for #821

## Implementation

### Steps
1. `internal/state/usage_test.go`: add `TestTokensCounted` (table-driven, no store). It calls the existing `Tokens.Counted` (`usage.go:254`) and checks that input, output and cache write are summed and cache read is excluded.
2. `internal/state/store_test.go`: add `TestCloseoutsOf`, next to `TestOpenCloseouts`. It uses the existing helpers `newStore`, `tctx` and `Store.SetCloseout`, and calls the existing `Store.CloseoutsOf` (`jobs.go:441`).
3. `internal/state/store_test.go`: add `TestScannerJobs`, using the existing `Store.CreateJob` and `NewJob`. It calls the existing `Store.ScannerJobs` (`jobs.go:817`).
4. Run the package tests and the lint. No production code changes.

### Network inputs
None.

### Test plan
Test command: `go test ./internal/state/...`, then `make lint test`.
- `TestTokensCounted` in `usage_test.go`:
  - `Tokens{1,2,4,1000}` gives 7.
  - The zero value gives 0.
  - `Tokens{CacheRead: 5}` gives 0.
- `TestCloseoutsOf` in `store_test.go`:
  - Create jobs for issue 1 at stage "triage". Job A and job B get a plan via `SetCloseout(ctx, id, "prepared", json.RawMessage(`{}`))`. Job C gets none.
  - Create a job for issue 2 with a plan, and a job for issue 1 at stage "worker" with a plan.
  - `CloseoutsOf(ctx, 1, "triage")` must return exactly A and B, oldest first. The store clock is fixed, so created_at ties and the order falls to id, which is ULID order. Use `newStoreClock` and advance the clock between creates to make the order explicit.
  - Edge case: an issue or stage with no matches returns an empty result and a nil error.
  - Failure case: a cancelled context returns an error.
- `TestScannerJobs` in `store_test.go`:
  - Create "scanner" jobs for role "lint" at different clock times, a "scanner" job for another role, and a "triage" job with role "lint".
  - `ScannerJobs(ctx, "lint", 10)` returns only the lint scanner jobs, newest first.
  - `limit` 2 truncates the result to the two newest.
  - An unknown role returns an empty result and a nil error.
  - Check how `CreateJob` handles the `Issue` field for scanner jobs (Issue 0) before writing the cases.

### Risk
Low. Test-only changes in one package. No protected paths, public interfaces, migrations or security-sensitive code are touched. Issue #822 is in the same package and may add tests to the same files, so a trivial merge conflict is possible.

### Size
S (about 100 changed lines, which is M by line count, but tests only). Files touched: `internal/state/usage_test.go` and `internal/state/store_test.go`.
