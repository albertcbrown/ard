---
role: engineer
status: done
attempt: 1
---
Replaces the numeric literal 401 with http.StatusUnauthorized in a kube test, silencing the staticcheck ST1013 finding. No behaviour change.

## Changes
- internal/executor/kube/kube_test.go: line 72 uses http.StatusUnauthorized.

## Testing
Ran go test ./internal/executor/kube/...; all pass. Did not run make lint.

## Open issues
None.
