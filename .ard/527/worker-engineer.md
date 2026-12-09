---
role: engineer
status: done
attempt: 1
---
Adds doc comments to three exported methods of the fake GitHub client that the docs scanner reported as undocumented.

## Changes
- internal/github/fake/fake.go: doc comments above `Fake.CreateIssue`, `Fake.CreateLabel` and `Fake.CreatePR`, each starting with the method name.

## Testing
Ran gofmt -l on the package (clean), go build ./internal/github/... and go test ./internal/github/fake (pass). Did not run the full `make lint test`. No new tests; comments only.

## Open issues
None.
