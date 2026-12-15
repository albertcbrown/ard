# Plan for #1107

## Implementation

### Steps
1. `internal/timefmt/timefmt_test.go`, `TestLogReplaceAttr` (line 92): apply De Morgan's law to the negated parenthesised OR so staticcheck QF1001 clears. Replace `!(strings.Contains(buf.String(), "-08:00") || strings.Contains(buf.String(), "-07:00"))` with `(!strings.Contains(buf.String(), "-08:00") && !strings.Contains(buf.String(), "-07:00"))`. Optionally hoist `out := buf.String()` for readability. The logic is unchanged.

### Network inputs
None.

### Test plan
- `go test ./internal/timefmt/` runs `TestLogReplaceAttr`; it passes as before (the output has `time=` and a -08:00 or -07:00 offset).
- Failure case: removing the offset from the output would still fail the test.
- `make lint test` shows no QF1001 finding in internal/timefmt.

### Risk
Low. Test-only change, no protected paths or public interfaces.

### Size
S. Files: internal/timefmt/timefmt_test.go.
