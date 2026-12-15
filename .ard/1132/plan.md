# Plan for #1132

## Implementation

### Steps
1. `internal/ui/keys.go` (~line 356, the `case "open":` branch): replace `switch { case m.view == 5: ... default: ... }` with `switch m.view { case 5: m.calmOpen = !m.calmOpen; default: m.openDetail(m.sel()) }`. This clears QF1002 with no behaviour change.
2. `internal/ui/view.go` (~line 365, loop in the box-drawing function): replace `switch { case i == 0: ... case i == 1: ... }` with `switch i { case 0: text = joinEnds(text, brand, inner); case 1: text = joinEnds(text, ver, inner) }`.
3. Run `gofmt` via `make fmt`, then `make lint test`.

### Network inputs
None.

### Test plan
- Existing tests in `internal/ui` cover both paths (open key on view 5 toggles calmOpen, other views open detail; header box rows 0 and 1 carry brand and version). Run `go test ./internal/ui/` then `make lint test`.
- Expected: no QF1002 findings for these two files, all tests pass.
- Edge: `m.view` values other than 5 take the default branch; rows i >= 2 get no joinEnds. No new tests needed.

### Risk
Low. Pure refactor of two switches, no public interface, protected path, migration or concurrency involved.

### Size
S. Files: `internal/ui/keys.go`, `internal/ui/view.go`.
