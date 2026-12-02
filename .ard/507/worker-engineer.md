---
role: engineer
status: done
attempt: 1
---
Adds doc comments to the exported methods of the kube API fake, so the docs scanner no longer reports CreatePod, CreateSecret and DeletePod. Comment-only change.

## Changes
- internal/executor/kube/api/fake/fake.go: doc comments on CreatePod, DeletePod, CreateSecret, and also GetPod, ListPods, DeleteSecret and ListEvents, each starting with the method name and describing its existing behaviour.

## Testing
Ran gofmt -l on the package (clean), go vet ./internal/executor/kube/api/... and go test ./internal/executor/kube/... (all pass). No new tests, since behaviour is unchanged. I did not run make lint test.

## Open issues
None.
