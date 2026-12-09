---
role: engineer
status: done
attempt: 1
---
Adds doc comments to three exported methods of the GitHub fake that the docs scanner reported as undocumented. Comment-only change.

## Changes
- internal/github/fake/fake.go: doc comments on Fake.GetIssue, Fake.GetPR and Fake.GetMergeSettings, each starting with the method name and directly above the declaration.

## Testing
gofmt -l reports nothing; go build ./internal/github/... and go test ./internal/github/fake pass. I did not run the full `make lint test`.

## Open issues
None.
