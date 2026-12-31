# Plan for #1424

## Implementation

### Steps
1. In `internal/ui/operator.go`, function `operatorGlobalKey`, the `if m.op.zoom {` block (about line 139): change `switch {` to `switch a {`. Rewrite the cases as `case "operator_zoom", "back":`, `case "operator_focus":`, `case "help":` and `case "quit":`. Keep each body as it is. This clears the QF1002 finding and changes no behaviour.
2. Run `gofmt` on the file (`make fmt`), then `make lint test`.

### Network inputs
None.

### Test plan
- No new tests: this is a behaviour-preserving refactor. The existing `internal/ui` tests, including any operator zoom tests, must still pass with `make test`.
- `make lint` must no longer report QF1002 for `internal/ui/operator.go`.
- Edge case: while zoomed, a key that maps to none of the four actions must still fall through and return `m, true`.

### Risk
Low. One switch in one file, with no public interface, migration, security or protected path involved.

### Size
S. Files touched: `internal/ui/operator.go`.
