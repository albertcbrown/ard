---
role: eng-review
status: done
attempt: 1
verdict: approve
---
The change replaces `e.Globals.LogLevel` with the promoted `e.LogLevel` at `internal/servecmd/serve.go:212`. `cli.Env` embeds `Globals`, so behaviour is unchanged and this clears the QF1008 finding. It matches plan.md. Approved.

## Checks
- Build: `go build ./internal/servecmd` compiles.
- Lint: I did not run `make lint`. The change is one selector, and I confirmed by reading `internal/cli/app.go` that `Env` embeds `Globals`.
- Diff coverage: skipped. The change adds no new logic, and plan.md calls for no new tests.
