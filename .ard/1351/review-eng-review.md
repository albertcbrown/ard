---
role: eng-review
status: done
attempt: 1
verdict: approve
---
The change bumps doublestar/v4 from v4.10.7 to v4.10.9 in go.mod and go.sum only, as the issue asks. It builds and the tests of the package that uses it pass. Approved.

## Checks
- `go mod verify`: all modules verified, so go.sum matches the downloaded module.
- `go build ./...`: clean.
- `go test ./internal/config` (the only package importing doublestar): passes.
- Lint and diff coverage: skipped, because the change adds no code lines.
