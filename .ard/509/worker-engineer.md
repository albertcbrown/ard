---
role: engineer
status: done
attempt: 1
---
Adds a doc comment to the fake kube client's ListPods describing its selector semantics, so the scanner finding is cleared.

## Changes
- internal/executor/kube/api/fake/fake.go: ListPods doc comment (equality selector, empty matches all, unsupported selector errors, injected error returned first).

## Conflicts
- internal/executor/kube/api/fake/fake.go: main had added its own ListPods comment; merged both into one comment, keeping the plan's text plus main's note about injected errors.

## Testing
Ran gofmt and go build on the package; clean. Comment-only change, no behaviour change.

## Open issues
None.
