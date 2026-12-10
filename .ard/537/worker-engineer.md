---
role: engineer
status: done
attempt: 1
---
Adds the missing doc comment to the fake GitHub client's UpdatePR method, which the docs scanner reported as undocumented. Comment only; no behaviour change.

## Changes
- internal/github/fake/fake.go: doc comment above `Fake.UpdatePR`, starting with its name.

## Testing
Ran gofmt (clean) and `go build ./internal/github/...` (ok). Did not run the full `make lint test`, since only a comment changed.

## Open issues
None.
