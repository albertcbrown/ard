---
role: engineer
status: done
attempt: 1
---
Makes the unchecked error returns in the init command explicit, so the errcheck linter reports nothing for `internal/initcmd`. Behaviour and output are unchanged.

## Changes
- `internal/initcmd/initcmd.go`: console writes now discard their result with `_, _ =`. The deferred `Close` and `os.RemoveAll` calls are wrapped as `defer func() { _ = ... }()`.
- `internal/initcmd/local.go`: the same treatment for console writes and the deferred `os.Remove`. The two error-path `tmp.Close()` calls become `_ = tmp.Close()`, so the original write error is still returned. The final `tmp.Close()` was already checked.

## Testing
- `go build ./...` succeeded.
- `go test ./internal/initcmd/` passed.
- `golangci-lint run ./internal/initcmd/` reported 0 issues.
- `gofmt -l` listed no files.
- I did not run the full `make fmt lint test`.
- No new tests, because behaviour is unchanged.

## Open issues
None.
