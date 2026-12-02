# Plan for #540

## Implementation

### Steps
1. `internal/imagescan/imagescan.go`, line 32: add a doc comment directly above `func (f Finding) String() string`, e.g. `// String formats the finding as "/path: rule" for a name hit (Line 0), or "/path:line: rule" for a content hit. It never includes the matched text.` The comment starts with the method name, per Go doc conventions. No code change.

### Network inputs
None.

### Test plan
- No new tests; behaviour is unchanged. Run `make lint test`.
- Check that the docs scanner no longer reports `Finding.String`.

### Risk
Low. Comment only; no protected paths, interfaces or behaviour touched.

### Size
S. Files touched: `internal/imagescan/imagescan.go`.
