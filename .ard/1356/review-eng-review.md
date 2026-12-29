---
role: eng-review
status: done
attempt: 1
verdict: approve
---
The change bumps `github.com/charmbracelet/x/ansi` from v0.12.2 to v0.12.3 in go.mod and go.sum only. This is what the issue asks for. Approved.

## Checks
- `go build ./...` succeeded and `go mod verify` reported "all modules verified".
- `go test ./...` passed for the packages in the tail of the output I read.
- Lint: skipped. The change touches only module files and adds no code lines.
- Diff coverage: skipped, because the change adds no code lines.
- I did not re-check the go.sum hashes against the module proxy. `go mod verify` passed locally.
