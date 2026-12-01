# Plan for #487

## Implementation

### Steps
1. Add new file `internal/executor/kube/api/client_test.go` (package `api`, same as `rest_test.go`, which has no existing test for `StatusError.Error` in `client.go:24`). Add a table-driven `TestStatusErrorError` that builds `&StatusError{Code, Reason, Message}` and calls `.Error()` by name. Do not redeclare `ctx`, which `rest_test.go` already defines.
2. Cases compare against the exact format `kube: status %d %s: %s`. Also assert that a `*StatusError` returned as `error` and wrapped with `fmt.Errorf("x: %w", err)` still formats with the same text via `errors.As`.
3. Run `make lint test`.

### Network inputs
None.

### Test plan
- `TestStatusErrorError` in `internal/executor/kube/api/client_test.go`:
  - `forbidden`: Code 403, Reason "Forbidden", Message "no" -> `kube: status 403 Forbidden: no`.
  - `empty fields` (edge case): zero value -> `kube: status 0 : `.
  - `wrapped`: the same error wrapped with %w, recovered via `errors.As`, gives the same string.
- Command: `make test`, or `go test -cover ./internal/executor/kube/api/`. Statement coverage of `Error` should be 1 of 1.
- Failure case: a wrong expected string fails the test.

### Risk
Low. Test-only change with no production code, no protected paths, no interfaces, no concurrency.

### Size
S (about 35 changed lines). Files touched: `internal/executor/kube/api/client_test.go` (new).
