---
role: engineer
status: done
attempt: 1
---
Adds the missing doc comment on the exported `Fake.ListPods` method in the kube API fake, clearing the docs scanner finding. No behaviour change.

## Changes
- internal/executor/kube/api/fake/fake.go: doc comment above `ListPods` describing the selector format and empty-selector behaviour.

## Testing
Ran gofmt on the file (clean) and `go test ./internal/executor/kube/api/fake` (pass). Did not run the full `make lint test`. No new tests; the change is comment-only.

## Open issues
None.
