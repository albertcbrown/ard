# Plan for #1138

## Implementation

### Steps
1. `internal/servecmd/serve.go` line 212: change `cli.NewLogger(e.Globals.LogLevel, lf)` to `cli.NewLogger(e.LogLevel, lf)`. `e` is `*cli.Env`, which embeds `Globals` (`internal/cli/app.go`), so `LogLevel` is promoted. This clears staticcheck QF1008 with no behaviour change.

### Network inputs
None.

### Test plan
- No new tests; behaviour is unchanged.
- Run `make lint test` (also `go build ./...`). Expect no QF1008 finding for `internal/servecmd/serve.go`, and all tests pass.

### Risk
Low. One selector in one file. It touches no protected path, public interface, migration or concurrency code.

### Size
S (1 changed line). Files: `internal/servecmd/serve.go`.
