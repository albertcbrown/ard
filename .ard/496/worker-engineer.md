---
role: engineer
status: done
attempt: 1
---
Adds doc comments to three exported DryRun methods that the docs scanner reported as undocumented.

## Changes
- internal/effects/dryrun.go: doc comments for UpdateIssue, UpdateIssueBody and UpdateLabel.

## Testing
Ran gofmt -l internal/effects (clean) and go test ./internal/effects/... (pass). Did not run the full make lint test. No new tests, since only comments changed.

## Open issues
None.
