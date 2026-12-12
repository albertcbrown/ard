# Plan for #816

## Implementation

### Steps
1. `internal/configcmd/config.go`, `Check`: prefix the seven best-effort stderr writes (lines 48, 65, 69, 73, 76, 79) with `_, _ =`, e.g. `_, _ = fmt.Fprintln(e.Stderr, ...)`, `_, _ = fmt.Fprint(...)`, `_, _ = fmt.Fprintf(...)`. A failed diagnostic write to stderr has no useful recovery, and the repo already uses this pattern (`internal/cli/run.go:34`).
2. `internal/configcmd/config.go`, `loadRef` line 120: replace `defer os.RemoveAll(tmp)` with `defer func() { _ = os.RemoveAll(tmp) }()`. Temp-dir cleanup is best-effort, matching `internal/configsrc/configsrc.go:192`.
3. Run `make lint test`. No behaviour changes.

### Network inputs
None.

### Test plan
- No new tests: behaviour is unchanged. Run `go test ./internal/configcmd/...` and then `make lint test`.
- Confirm golangci-lint's errcheck no longer reports any finding in `internal/configcmd/config.go`.

### Risk
Low. Lint-only edits to one file; not a protected path, no interface, migration, security or concurrency impact.

### Size
S. Files touched: `internal/configcmd/config.go` (about 8 lines).
