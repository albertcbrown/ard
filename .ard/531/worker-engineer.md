---
role: engineer
status: done
attempt: 1
---
Adds doc comments to three exported methods of the GitHub test fake that the docs scanner reported as undocumented. Comments only; no behaviour change.

## Changes
- internal/github/fake/fake.go: doc comments for Fake.ListComments, Fake.ListCheckRuns and Fake.ListCommitStatuses, each starting with the method name. The "fault injected" claim was checked against beginRead.

## Testing
Ran gofmt (clean), go build and go vet on internal/github/... (no errors). Did not run the full `make lint test`; the change is comment-only. No tests added.

## Open issues
None.
