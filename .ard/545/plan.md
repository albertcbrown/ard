# Plan for #545

## Implementation

### Steps
1. `internal/scanner/finding.go:76`: add `// Error reports the invalid line number and the reason, as "line N: msg".` above `func (e DecodeError) Error() string`. Reason: doc finding.
2. `internal/scanner/finding.go:81`: add `// Error joins the messages of every invalid line into one "invalid scanner output: ..." string.` above `func (e DecodeErrors) Error() string`.
3. `internal/scanner/loop.go:54`: the three one-line methods Name, Claims, Interval sit together. Add `// Claims reports that the scanners loop claims work, so the controller counts it as one.` above `Claims` (check controller.Loop in internal/controller for the exact meaning of Claims and word the comment to match). Optionally also document Name and Interval, keeping the one-line form.
4. Run `gofmt` via `make fmt`. Comment-only; no behaviour change.

### Network inputs
None.

### Test plan
- No new tests; comment-only change.
- Run `make lint test`; the existing `loop_test.go` Claims assertion (line 119) must still pass.
- Edge: each comment starts with the method name (Go doc convention).

### Risk
Low. Comments only; no protected paths, interfaces or behaviour touched.

### Size
S. Files: internal/scanner/finding.go, internal/scanner/loop.go.
