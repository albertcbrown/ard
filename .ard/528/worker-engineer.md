---
role: engineer
status: done
attempt: 1
---
Adds Go doc comments to three undocumented exported methods of the GitHub fake (GetApp, CreateReview, DeleteBranch). Comments only; no behaviour change.

## Changes
- internal/github/fake/fake.go: doc comments above GetApp, CreateReview and DeleteBranch.

## Testing
Ran gofmt -l (clean) and go test ./internal/github/... (passes). No new tests; behaviour is unchanged.

## Open issues
None.
