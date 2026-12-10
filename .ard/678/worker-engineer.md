---
role: engineer
status: done
attempt: 1
---
Fixes the two errcheck findings in internal/committer by handling the unchecked Close calls, with no behaviour change.

## Changes
- internal/committer/request.go: the read-only file's deferred Close is an explicit discard.
- internal/committer/init_test.go: TestInitDryRun closes the dry-run effects in t.Cleanup and reports a failure with t.Errorf.

## Testing
`go test ./internal/committer/` passes. `make lint` reports no findings in internal/committer. No new tests were needed.

## Open issues
- `make lint` prints a parse error for internal/roles/testdata/docs/skips/src/_x.go, a file this change does not touch.
