# Plan for #1324

## Implementation

### Steps
1. In `internal/config/render.go` line 201, replace `needsHumanYAML{MinSize: nh.MinSize, MinRisk: nh.MinRisk, Areas: nh.Areas}` with `needsHumanYAML(nh)`. `NeedsHuman` (`internal/config/types.go`) and `needsHumanYAML` have identical field names and types (MinSize, MinRisk string; Areas []string); struct tags are ignored in conversions, so it compiles. This clears staticcheck S1016.

### Network inputs
None.

### Test plan
- Run `go test ./internal/config/...` (existing render tests must pass unchanged), then `make lint test`.
- Edge: a config with no needs-human rules still renders no `triage` block (the `nh.Any()` guard is unchanged).
- Note: if a field is later added to only one of the two structs, the conversion stops compiling, which is the intended safeguard.

### Risk
Low. One line, no behaviour change, no protected paths or public interfaces.

### Size
S. Files touched: `internal/config/render.go`.
