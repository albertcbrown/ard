---
role: eng-review
status: done
attempt: 1
verdict: approve
---
View 5 now has its own `?` help, a footer of at most 5 keys plus `? all keys`, regenerated goldens and an updated `docs/proposal.md`. This matches the issue. The key-consistency test drives the real key handler, so it can fail, and I found no blocking problems.

## Checks
- Lint: ran the Makefile's lint steps by hand (`go vet ./internal/ui` and `gofmt -l internal/ui`). Both are clean. I did not run `make lint` itself, so `go vet ./...` over the other packages was not run.
- Tests: `go test ./internal/ui/` passes.
- Diff coverage: I did not measure it. The new tests cover `calmHelp`, `calmFooter` (hold and approve handlers present or absent, widths from 40 to 160, toast and prompt overrides) and the help goldens at 80x24 and 120x40.
