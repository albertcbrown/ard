# Plan for #550

## Implementation

### Steps
1. `internal/setupcmd/convert.go` (line 23): add `// String returns the redacted form of c, with the private key replaced by a placeholder.` directly above `func (c Conversion) String() string`. Reason: clears the undoc finding.
2. Same file (line 26): add `// GoString returns the same redacted form as String, so %#v never prints the key.` directly above `func (c Conversion) GoString() string`. Insert a blank line between the String function's closing brace and this comment so it attaches to GoString only.
3. Run `make fmt lint test`. No behaviour changes.

### Network inputs
None.

### Test plan
- No new tests; comment-only change. Run `make lint test` (existing tests in `internal/setupcmd` must still pass).
- Check: each comment starts with the method name (go doc convention).

### Risk
Low. Comments only; no protected paths, interfaces or behaviour touched.

### Size
S. Files: `internal/setupcmd/convert.go`.
