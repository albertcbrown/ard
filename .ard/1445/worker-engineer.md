---
role: engineer
status: done
attempt: 1
---
Adds a table-driven test that calls `OutstandingTriage` directly, so the scanner finding for the labels package is resolved. No production code changes.

## Changes
- `internal/labels/waiting_test.go`: new `TestOutstandingTriage` with nine cases. They cover empty input, pending as lead, lead done, role request, role done, label order, duplicates, mixed done and outstanding, and non-triage labels ignored. Added the `slices` import.

## Testing
- `go test ./internal/labels/` passes.
- `go vet ./internal/labels/` and `gofmt -l` are clean.
- `go test ./...` passes.

## Open issues
- `make lint test` timed out in my sandbox after 2 minutes, so I ran `go vet`, `gofmt` and `go test ./...` separately instead. I did not run the repository's linter.
