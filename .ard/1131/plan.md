# Plan for #1131

## Implementation

### Steps
1. In `internal/executor/kube/roleimage.go` (around line 258, the token-response switch in the role-image digest lookup): change `switch {` to `switch resp.StatusCode {`, `case resp.StatusCode == 200:` to `case 200:`, and `case resp.StatusCode == 401 || resp.StatusCode == 403 || resp.StatusCode == 404:` to `case 401, 403, 404:`. Leave the bodies and `default` unchanged. This matches the tagged switch already used for the manifest HEAD response below it, and behaviour does not change.

### Network inputs
None.

### Test plan
- Run `make lint` and confirm QF1002 is no longer reported for roleimage.go.
- Run `make test`, or `go test ./internal/executor/kube/...`, and confirm the existing tests pass. Look for any roleimage test that covers the token statuses 200, 401/403/404 and other (for example 500). If one exists, it is enough. If none exists, add a small httptest case in the existing roleimage test file.
- Edge cases: 403 and 404 return "" with no error, and 500 returns the "token request: status 500" error.

### Risk
Low. This is a behaviour-preserving refactor with no public interface changes and no protected paths. Issue #1144 touches the same package, so a merge conflict is possible.

### Size
S. One file is touched: `internal/executor/kube/roleimage.go` (about 3 lines).
