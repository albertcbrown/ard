---
role: engineer
status: done
attempt: 1
---
Adds unit tests in internal/closeout for ReviewPassed, the exported Sanitize and the adapter's Commit method, which the missing-tests scanner reported as untested. No behaviour change.

## Changes
- internal/closeout/reviewpassed_test.go (new): table test for ReviewPassed (no jobs, done, newest wins, other role/PR skipped, phase not closed, outcome not done, no review plan, head moved, empty SHA, undecodable record) and a store-error test.
- internal/closeout/commit_test.go (new): TestAdapterCommit covers the "no main committer" and "no branch committer" errors, and a call routed to Branches with a zero config (ErrInvalid from Branches, not from the adapter).
- internal/closeout/comment_test.go: TestSanitizeExported calls the exported Sanitize.

## Testing
Ran `go vet` and `go test ./internal/closeout/`; all pass, gofmt clean. Not run: the full `make lint test`.

## Open issues
- The adapter's success path (routing to a real committer) is not covered; it needs a git repository and is tested in internal/committer. The scanner may keep part of that finding open.
