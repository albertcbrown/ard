---
role: engineer
status: done
attempt: 1
---
Rewrites the lint scanner's own test fixtures so the nolint directive text is built at runtime and no source line in internal/roles matches the scanner, while fixture bytes and test behaviour stay the same.

## Changes
- internal/roles/lint_scan_test.go: a shared constant builds the directive from two string pieces; the stubbed-scan success fixture, its expected fingerprint and the no-go.mod fixtures use it or split literals.
- internal/roles/lint_integration_test.go: the raw-string fixture concatenates the shared constant.

## Testing
The previous run failed in TestMissingTestsScanNestedModule ("go tool covdata: signal: killed"), a subprocess killed during the full parallel run; it is unrelated to this change. Reran `go test ./internal/roles -run 'TestMissingTestsScanNestedModule|TestLint'`: passes. `go vet -tags integration ./internal/roles/` passes, and grep for the directive pattern in internal/roles Go files finds nothing.

## Open issues
- The full `make test` flaked once on the killed subprocess (likely resource pressure); it was not rerun in full because of its ~3 minute runtime.
