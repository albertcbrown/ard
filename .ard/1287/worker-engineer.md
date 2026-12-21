---
role: engineer
status: done
attempt: 1
---
Adds tests that call `SyntheticOpen` and `FirstLine` by name, so the missing-tests findings for the scanner package are covered. No production code changes.

## Changes
- `internal/scanner/synthetic_open_test.go` (new): `TestSyntheticOpen` (table-driven, real scannerdb store: empty, distinct synthetic issues, fixed, real issue, mix), `TestSyntheticOpenStoreError` (Findings and Suppressions errors, via an `errStore` wrapper), and `TestFirstLine` (empty, trim, CRLF, control chars, 200-rune cap, plain, whitespace-only).

## Testing
Ran `go vet` and `go test` in `internal/scanner`; both pass, and gofmt reports nothing. I did not run `make lint test`.

## Open issues
None.
