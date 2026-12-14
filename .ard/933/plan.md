# Plan for #933

## Implementation

### Steps
Idiom (already used in internal/costs/costs_test.go): discard explicitly with `_ =` / `_, _ =`. No behaviour change. Each step builds on its own.

1. `internal/github/transport.go`: line 31 `req.Body.Close()` -> `_ = req.Body.Close()`; lines 127 and 151 `resp.Body.Close()` -> `_ = resp.Body.Close()`; line 150 `io.Copy(...)` -> `_, _ = io.Copy(...)`. Reason: the body is drained or dropped on a path that already returns another error or retries, so a close or copy error has nowhere useful to go.
2. `internal/github/auth.go:172`, `connect.go:81`, `graphql.go:39`, `scoped.go:106,139`: `defer resp.Body.Close()` -> `defer func() { _ = resp.Body.Close() }()`. Reason: read-side close after the body was consumed; a plain `defer _ = ...` is not valid Go.
3. `internal/github/ghcli.go:46`: `fmt.Fprintln(out, ...)` -> `_, _ = fmt.Fprintln(out, ...)`. Reason: advisory notice to a user writer.
4. Tests, same idioms: `auth_test.go` (lines 127, 181 Close; 148, 156 Fprintf; 246 Fprint), `scoped_test.go` (59 Fprintf, 63 Fprint), `transport_test.go` (50, 55 Fprint; 184, 213, 241, 267, 308, 343 Close, using the deferred-closure form where they are `defer`), `http_test.go` (Fprint at 132, 136, 180, 184, 355, 358, 629, 633, 845, 849, 871, 878, 882, 919, 923, 947, 951; io.WriteString at 72, 522, 656 -> `_, _ = io.WriteString`). Line numbers are from the scan; re-find by running the linter, as they may have moved.
5. Do not change .golangci config or anything under .ard/ or .github/. Keep http_test.go edits to those lines only, since #904 also edits that file.

### Network inputs
None.

### Test plan
- No new tests: behaviour is unchanged. Run `make lint test` (go vet, gofmt, go test ./...), and `go test ./internal/github/...`.
- If golangci-lint is available locally, run `golangci-lint run ./internal/github/...` and expect no errcheck findings; otherwise confirm each listed line is fixed by reading the diff.
- Edge: no `defer _ = x` (syntax error); deferred closures must not shadow `resp`.

### Risk
Low. Mechanical, no public interface, migrations, concurrency or protected paths touched. Only merge risk is a rebase conflict with #904 in http_test.go.

### Size
S to M (about 60 to 80 changed lines). Files: internal/github/{auth,connect,ghcli,graphql,scoped,transport}.go and {auth,http,scoped,transport}_test.go.
