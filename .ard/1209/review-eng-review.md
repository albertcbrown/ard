---
role: eng-review
status: done
attempt: 1
verdict: approve
---
The change bumps charmbracelet/x/ansi from v0.12.0 to v0.12.1 in go.mod and go.sum only, as the issue asks. Approved.

## Checks
- `go mod verify`: all modules verified, so go.sum matches the downloaded module.
- `go build ./...` and `go vet ./...`: no errors. Their output was only dependency download lines.
- Repo lint entry point and tests: not run. Only the build and vet checks above were run, so I did not confirm that the existing tests pass with v0.12.1.
- Diff coverage: skipped; the change adds no code lines.
