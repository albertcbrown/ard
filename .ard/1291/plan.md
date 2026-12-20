# Plan for #1291

## Implementation

### Steps
1. New file `internal/reaper/tidy_test.go` (package `reaper`; a separate file avoids conflicts with open issue #1251, which edits `reaper.go` and `reaper_test.go`). Add test-only fakes:
   - `type tidyCleaner struct { calls []executor.CleanupOptions; err error }` implementing `Cleaner` (`Cleanup(ctx, h, o) error`): records `o` and returns `err`.
   - `type tidyStore struct { FinishStore; cleaned []string; err error }` embedding the `FinishStore` interface (left nil) and overriding only `MarkCleaned(ctx, id) error`, which records the id and returns `err`.
   - Reuse `quiet` from `harness_test.go` as the logger. Use `closeout.Outcome*` constants and `executor.Handle{JobID: "j1"}`.
2. Add `TestFinisherTidy`, a table test calling `f.Tidy(ctx, state.Job{ID: "j1"}, h, out)` directly. Cases are listed under Test plan.
3. Run `go test ./internal/reaper/` then `go test ./...`. No production code changes.

### Network inputs
None.

### Test plan
File: `internal/reaper/tidy_test.go`, test `TestFinisherTidy` (subtests by name). Command: `go test ./internal/reaper/ -run TestFinisherTidy -cover`, then `make test`.
- keeps-worktree-outcomes: for each of `OutcomeFailed`, `OutcomeRetry`, `OutcomeLimited`, `OutcomeNeedsHuman`, `OutcomeNeedsNetwork`, with a handle and Cleaner. Expect one Cleanup call with `KeepWorktree: true` and no MarkCleaned.
- keep-outcome-cleanup-error: the Cleaner errors. Expect no panic, no MarkCleaned, and one call.
- keep-outcome-empty-handle: `Handle{}`. Expect no Cleanup call and no MarkCleaned.
- keep-outcome-nil-cleaner: `Cleaner` nil. Expect no panic and no MarkCleaned.
- normal-close-out: `OutcomeDone`. Expect one Cleanup with `KeepWorktree: false`, then MarkCleaned("j1").
- cleanup-error: `OutcomeDone` with a Cleaner error. Expect MarkCleaned is not called.
- empty-handle: `OutcomeDone` with `Handle{}`. Expect no Cleanup and MarkCleaned called.
- nil-cleaner: `OutcomeDone` with a nil Cleaner. Expect MarkCleaned called.
- mark-cleaned-error: MarkCleaned returns an error. Expect no panic (the error is logged only).
This takes the 7 of 11 statements to full coverage of `Finisher.Tidy` (`internal/reaper/finish.go:392`).

### Risk
Low. Test-only change in one new file. No protected paths, public interfaces, migrations or security-sensitive code. Fakes are used without shared state, so there is no concurrency.

### Size
S (about 100 changed lines, but only one new test file). Files: `internal/reaper/tidy_test.go` (new).
