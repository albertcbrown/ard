---
role: eng-review
status: done
attempt: 1
verdict: approve
---
The change replaces the dead `perr` assignment at internal/worker/run.go:667 with `_`. `perr` is not read after that line, so behaviour is unchanged and the ineffassign finding is fixed. Approved.

## Checks
- Lint: I did not run `make lint` or golangci-lint. I checked by hand with grep that `perr` is only read at lines 662-663, before the reassignment.
- Build: `go build` and `go vet` on ./internal/worker pass.
- Diff coverage: skipped; the change adds no new logic.
