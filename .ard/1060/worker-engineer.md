---
role: engineer
status: done
attempt: 1
---
Explicitly discards the unactionable errors from Close, Release and the best-effort `logs:` stderr write in internal/servecmd, so errcheck no longer reports them. Behaviour is unchanged.

## Changes
- serve.go, uilog.go, scannerinfo.go: `_ = x.Close()` / `defer func() { _ = x.Close() }()` style; the `logs:` line uses `_, _ = fmt.Fprintln(...)`. Defer order is unchanged.
- rebuild_test.go, serve_test.go, uilog_test.go: same pattern for Close and Release calls.

## Testing
- `go test ./internal/servecmd/` passes.
- `golangci-lint run ./...` in internal/servecmd reports no errcheck findings in the six touched files. gofmt is clean.
- No new tests; the change is mechanical.

## Open issues
- golangci-lint still reports errcheck findings in other files of this package (for example rebuild.go, reaping.go, budget_test.go). They are not in this issue's list and were left alone.
