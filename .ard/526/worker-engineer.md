---
role: engineer
status: done
attempt: 1
---
Adds doc comments to three exported methods of the fake GitHub client that the docs scanner reported as undocumented. Comments only; no behaviour change.

## Changes
- internal/github/fake/fake.go: doc comments for Fake.AppID, Fake.AddLabels and Fake.CreateComment, each starting with the method name.

## Testing
Ran `go test ./internal/github/...` (all pass), `gofmt -l` (clean) and `go doc ./internal/github/fake Fake.AppID` (comment shown). Did not run the full `make lint test`.

## Open issues
None.
