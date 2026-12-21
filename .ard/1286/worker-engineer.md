---
role: engineer
status: done
attempt: 1
---
Adds tests that call Local.WorkEntries and Local.RemoveWorkEntry by name and execute them, closing the missing-tests findings. No production code changed.

## Changes
- internal/executor/local/local_test.go: TestWorkEntriesAndRemoveWorkEntry (two entries listed, one with a read-only subtree removed, the other kept), TestWorkEntriesEmptyRoot, TestRemoveWorkEntryRejectsOutside.

## Testing
Ran `go test ./internal/executor/local/ -run 'WorkEntr|RemoveWorkEntry' -v` (pass) and `go test ./internal/executor/...` (see below). gofmt clean. `make lint test` was not run.

## Open issues
- Full `make lint test` and the coverage measurement were not run.
