# Plan for #489

## Implementation

### Steps
1. Edit `internal/config/errors.go`, line 15: add above `func (e *Error) Error() string` the comment `// Error implements the error interface. It returns "File: Msg", or "File: Key: Msg" when Key is set.`
2. Same file, line 28: above `func (es Errors) Error() string` add `// Error implements the error interface. It joins the message of every contained Error with newlines.`
3. Same file, line 36: above `func (es Errors) Unwrap() []error` add `// Unwrap returns the contained errors so errors.Is and errors.As match any of them.`
No code behaviour changes; comments only, so the build passes after each step.

### Network inputs
None.

### Test plan
- No new tests. Run `make lint test`; all existing tests in `internal/config` must still pass.
- Check that the docs scanner no longer reports the three findings (comments start with the method name, directly above the declaration).

### Risk
Low: comment-only change in one file, not a protected path, no interface change.

### Size
S (about 3 changed lines). Files: `internal/config/errors.go`.
