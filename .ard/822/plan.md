# Plan for #822

## Implementation

### Steps
1. New file `internal/state/recentjobs_test.go` (new file, so it cannot conflict with #821, which edits `store_test.go` and `usage_test.go`): add `TestRecentJobs`. It uses the existing helpers `newStoreClock`, `tctx` and the existing `Store.CreateJob`/`NewJob`, and calls the existing `Store.RecentJobs(ctx, limit)` (`jobs.go:806`).
2. New file `internal/state/validmodel_test.go` (new): add table-driven `TestValidModel` calling the existing `ValidModel` (`usage.go:40`).
3. Run `go test ./internal/state/...`, then `make lint test`. No production code changes.

### Network inputs
None.

### Test plan
Test command: `go test ./internal/state/...`, then `make lint test`.
- `TestRecentJobs` in `recentjobs_test.go`:
  - Create jobs with `newStoreClock`, advancing the clock between creates: triage issue 1 (A), worker issue 2 (B), worker issue 1 (C), plus a scanner job (`Stage: "scanner"`, `Issue: 0`, role "lint") that must be excluded.
  - `RecentJobs(ctx, 10)` returns C, B, A (newest first) and no scanner job.
  - `limit` 2 returns C and B.
  - Jobs created at the same clock instant are ordered by id descending (ULID order).
  - Empty store returns an empty result and a nil error.
  - Failure case: a cancelled context returns a non-nil error.
- `TestValidModel` in `validmodel_test.go` (table-driven):
  - Valid: `claude-sonnet-5-5`, `a`, `vendor/model:1.2_x`, `m[1m]`, 100 characters of `a`.
  - Invalid: empty string, 101 characters, string with a space, string with a newline, `a;b`, non-ASCII `modèl`.

### Risk
Low. Test-only, two new files in one package, no protected paths, interfaces, migrations or security-sensitive code. Separate new files avoid merge conflicts with #821.

### Size
S (about 80 changed lines). Files touched: `internal/state/recentjobs_test.go` (new), `internal/state/validmodel_test.go` (new).
