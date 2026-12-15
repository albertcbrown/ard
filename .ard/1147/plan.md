# Plan for #1147

## Implementation

### Steps
1. In `internal/github/transport.go` line 233, in the retry loop of the transport's round-trip method, change `var serverBackoff time.Duration = time.Second` to `serverBackoff := time.Second`. `time.Second` is a typed `time.Duration` constant, so the inferred type is unchanged and `serverBackoff *= 2` and `t.jitter(serverBackoff)` still compile. This clears staticcheck ST1023.

### Network inputs
None.

### Test plan
- No new tests: the change does not alter behaviour. Existing tests in `internal/github` (transport retry and backoff tests) must pass.
- Run `make lint test`, and confirm ST1023 is no longer reported for `internal/github/transport.go`.

### Risk
Low. The change only drops a redundant type from a declaration. It touches no protected path, public interface, migration or concurrency code.

### Size
S (1 changed line). Files: `internal/github/transport.go`.
