---
role: engineer
status: done
attempt: 1
---
Adds a table-driven test that calls ResolveApps by name, closing the missing-tests finding. No production code changes.

## Changes
- internal/prgate/checks_test.go: TestResolveApps covering no pinned rule, pinned bot, user creator, empty slug, unpinned context, lookup error (wrapped, errors.Is) and mixed statuses.

## Testing
`go test ./internal/prgate/` and `go vet ./internal/prgate/` pass; the new test passes. gofmt reports nothing.

## Open issues
- `make lint` has no rule in this checkout, so only go vet and gofmt were run; the full `make test` was not run.
