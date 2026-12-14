---
role: engineer
status: done
attempt: 1
---
Makes the unchecked error returns in internal/github explicit (`_ =` / `_, _ =`) so the errcheck findings go away. No behaviour change.

## Changes
- transport.go, auth.go, connect.go, graphql.go, scoped.go: body closes discarded explicitly (`defer func() { _ = resp.Body.Close() }()` for defers); `io.Copy` discarded.
- ghcli.go: advisory `Fprintln` result discarded.
- auth_test.go, http_test.go, scoped_test.go, transport_test.go: `Fprint`, `Fprintf`, `io.WriteString` and `Body.Close` results discarded, on the flagged lines only.

## Testing
`golangci-lint run ./internal/github/...`: no errcheck findings remain. `go test ./internal/github/...` passes; gofmt clean.

## Open issues
- One unrelated staticcheck finding (ST1023, transport.go:91) remains; it is outside this issue.
- integration_test.go has an unchecked `resp.Body.Close` under a build tag; it was not in the scan, so left alone.
