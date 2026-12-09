---
role: engineer
status: done
attempt: 1
---
Adds doc comments to the three undocumented exported methods on the GitHub test fake (UpdateIssue, UpdateLabel, UpdateBranch). Comments only; no behaviour change.

## Changes
- internal/github/fake/fake.go: doc comment above each of the three methods, describing its behaviour and the errors it wraps.

## Testing
gofmt -l on the package prints nothing; go build and go test ./internal/github/... pass. No new tests, as the change is comments only. I did not run `make lint`.

## Open issues
None.
