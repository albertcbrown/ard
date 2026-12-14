# Plan for #985

## Implementation

### Steps
1. In `internal/ui/detail_test.go` (existing, package `ui`; imports `snapshot` and `testing` already), add `TestOpenText`, a table test of the unexported `openText(block *snapshot.BlockReason) string` (`internal/ui/detail.go:605`). No production change.
   Cases: nil block; `&snapshot.BlockReason{Code: snapshot.BlockWaiting}`; `&snapshot.BlockReason{Code: snapshot.BlockNeedsHuman}`; a code containing an escape sequence (`"x\x1b[31my"`) to show `Clean` is applied.

### Network inputs
None.

### Test plan
File `internal/ui/detail_test.go`, test `TestOpenText`:
- nil block -> `open · not blocked`
- waiting code -> `open · waiting`
- `snapshot.BlockNeedsHuman` -> `open · blocked (` + `Clean(code)` + `)`; assert the literal text for the code's value.
- code with an escape sequence -> output has no `\x1b`.
Run: `go test ./internal/ui -run TestOpenText`, then `make lint test`.
Edge: a non-nil block with an empty Code gives `open · blocked ()`.

### Risk
Low. Test-only, no protected paths, interfaces or migrations. #983 and #984 may also edit internal/ui tests, so merge conflicts are possible; adding the test as a new function at the end of the file keeps them small.

### Size
S. Files touched: `internal/ui/detail_test.go`.
