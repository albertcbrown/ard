---
role: engineer
status: done
attempt: 1
---
Adds direct tests for three exported gitx methods that no test called by name: EntryAt, ResetHard and FullVersion. No production code changes.

## Changes
- internal/gitx/export_test.go: TestEntryAt, a table over file, executable, symlink, directory, missing path, literal glob characters, bad paths and an unknown rev.
- internal/gitx/gitx_test.go: TestResetHard covers discarding worktree and index changes, moving HEAD to an earlier commit, and an unknown ref error.
- internal/gitx/version_test.go: TestFullVersion checks the result against `git --version` parsed by ParseVersion, and a missing binary gives an error.

## Testing
- `go test ./internal/gitx/ -run 'TestEntryAt|TestResetHard|TestFullVersion' -count=1`: pass.
- `go test ./internal/gitx/ -count=1`: pass. gofmt reports no changes.
- `make lint test` was not run.

## Open issues
- Issues #1163 and #1165 also add tests in internal/gitx; the new tests are appended at the end of each file to limit merge conflicts.
