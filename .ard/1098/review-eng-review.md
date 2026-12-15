---
role: eng-review
status: done
attempt: 1
verdict: approve
---
The change bumps charm.land/lipgloss/v2 from v2.1.0 to v2.1.1 in go.mod and go.sum only, as the issue asks. The build succeeds and the module checksums verify. Approved.

## Checks
- `go mod verify` reported all modules verified.
- `go build ./...` succeeded.
- `go vet ./...` output was cut off by `tail`, so I can't report its result.
- `make lint` was not run. The change touches no code, only dependency files.
- Diff coverage was skipped because the change adds no code lines.
- I did not re-check the go.sum hashes against the publisher's checksum database. They did pass `go mod verify`.
