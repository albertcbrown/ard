---
role: engineer
status: done
attempt: 1
---
Adds doc comments to three exported methods of the fake GitHub client, clearing the docs scanner findings. No behaviour changes.

## Changes
- internal/github/fake/fake.go: doc comments on Fake.ListLabels, Fake.ListPRs and Fake.ListPRFiles, each starting with the method name and directly above the declaration.

## Testing
Ran gofmt (clean), `go test ./internal/github/fake` (pass) and `go doc ./internal/github/fake Fake.ListPRs` (shows the new text). Did not run the full `make lint test`; the change is comments only.

## Open issues
None.
