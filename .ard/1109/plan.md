# Plan for #1109

## Implementation

### Steps
1. `internal/config/errors.go`, method `(*Error).Error`: replace `switch {` / `case e.Key == "":` with the tagged form `switch e.Key {` / `case "":`. Keep the `default` branch and both return expressions unchanged. This is what staticcheck QF1002 asks for, and output stays identical.

### Network inputs
None.

### Test plan
- Existing tests in `internal/config` cover `Error.Error` output. Run `go test ./internal/config/...`, then `make lint test`.
- If no test covers both forms, add a table-driven case in `internal/config` (new file `errors_test.go`, or the existing test file if one covers errors):
  - `Error{File: "a", Msg: "m"}` returns `"a: m"`.
  - `Error{File: "a", Key: "k", Msg: "m"}` returns `"a: k: m"`.
- Confirm `make lint` no longer reports QF1002 for `internal/config/errors.go`.

### Risk
Low. Behaviour-preserving rewrite of a single switch. No protected paths, public interface changes, migrations or concurrency.

### Size
S. Files: `internal/config/errors.go` (about 2 lines), optionally `internal/config/errors_test.go` (new).
