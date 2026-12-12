
## Implementation

### Steps
1. In `internal/configsrc/configsrc.go`, `(*Source).mergeShared` (line 273), replace `defer os.RemoveAll(ex)` with `defer func() { _ = os.RemoveAll(ex) }()`. Reason: errcheck flags the ignored error; cleanup of a temp dir is best effort, and the explicit discard matches the `_ = os.RemoveAll(ex)` on line 272 and the `discard` closure at line 196.

### Network inputs
None.

### Test plan
- No new tests: behaviour is unchanged. Run `go test ./internal/configsrc/...`, then `make lint test`; the errcheck finding at configsrc.go:273 should be gone.
- Edge: no other unchecked `os.RemoveAll` in the package (lines 105, 192, 196, 272 already discard; line 321 checks).

### Risk
Low. One line, no interface change, no protected paths.

### Size
S. Files touched: internal/configsrc/configsrc.go.
