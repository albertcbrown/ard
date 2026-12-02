# Plan for #611

## Implementation

### Steps
1. `internal/ui/ui_test.go`, `TestEscapesInert` (line ~129): replace `strings.ContainsAny(stripped, "\x1b\x07\x9b")` with `strings.ContainsAny(stripped, "\x1b\x07\u009b") || strings.IndexByte(stripped, 0x9b) >= 0`. The literal `"\x9b"` is a lone invalid UTF-8 byte, which SA1011 flags. `\u009b` checks the C1 CSI rune and `IndexByte` keeps the original raw-byte check, so test intent is unchanged. Leave the `evil` input string alone; it intentionally feeds the raw byte.
2. Run `make lint test`.

### Network inputs
None.

### Test plan
- Existing `TestEscapesInert` in `internal/ui/ui_test.go` must still pass at both sizes (80x24, 160x50).
- Command: `make lint test`; staticcheck must no longer report SA1011.
- Edge: raw 0x9b byte and U+009B rune both detected in output.

### Risk
Low: test-only change, no protected paths, no public interface.

### Size
S: `internal/ui/ui_test.go` (about 1 line).
