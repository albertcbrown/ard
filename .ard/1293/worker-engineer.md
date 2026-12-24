---
role: engineer
status: done
attempt: 1
---
Adds direct tests for `ParseLock` and `CheckSnapshot` in the starterdrift package, which the missing-tests scanner reported as never called by name.

## Changes
- `internal/starterdrift/drift_test.go`: table-driven `TestParseLock` covering empty input, a valid lock, invalid YAML, a non-string version, a non-mapping `files`, dropped bad entries (warnings in sorted key order) and a missing `files` key.
- `internal/starterdrift/origin_test.go`: `TestCheckSnapshot` with a matching lock (starter updated), no lock (edited and starter changed) and an empty snapshot directory.

## Testing
Ran `go test ./internal/starterdrift/`; it passes. The branch already held this implementation from an earlier run, so I made no new edits. I did not rerun `make lint`.

## Open issues
None.
