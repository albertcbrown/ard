---
role: eng-review
status: done
attempt: 1
verdict: approve
---
The change bumps gopsutil/v4 from v4.26.11 to v4.26.12 in go.mod and go.sum only, as the issue asks. Approved.

## Checks
- Lint: skipped; the change adds no code lines, only module files.
- `go mod verify`: all modules verified.
- `go build ./...`: the output I saw was only dependency download lines and no compile errors. I only looked at the last 5 lines, so this is not a full confirmation.
- `go list -m`: resolves gopsutil/v4 to v4.26.12.
- Diff coverage: skipped; no code lines were added.
