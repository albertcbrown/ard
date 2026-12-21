---
role: engineer
status: done
attempt: 1
---
Adds a table test that calls Finisher.Tidy directly, covering every branch, so the missing-tests finding for it is resolved. No production code changed.

## Changes
- internal/reaper/tidy_test.go (new): fakes for Cleaner and FinishStore (only MarkCleaned overridden), and TestFinisherTidy with cases for keep-worktree outcomes (plain, cleanup error, empty handle, nil Cleaner) and a normal close-out (cleanup, cleanup error, empty handle, nil Cleaner, MarkCleaned error).

## Testing
Ran gofmt, go vet and go test for ./internal/reaper (all pass, including the new test). Did not run the full suite.

## Open issues
None.
