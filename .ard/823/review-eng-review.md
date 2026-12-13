---
role: eng-review
status: done
attempt: 1
verdict: approve
---
The change adds a single TestName in the scannerdb package that opens DBs with two scanner names and asserts Name() returns each. It matches the issue and touches no production code. Approved.

## Checks
- Lint: no Makefile lint run; used fallback `go vet ./internal/state/scannerdb` and `gofmt -l`, both clean.
- Tests: `go test ./internal/state/scannerdb -run TestName -coverprofile=...` passes. Name is a one-line accessor, and the test asserts its return value in both cases, so the added lines are executed.
