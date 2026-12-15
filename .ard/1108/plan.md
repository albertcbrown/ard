# Plan for #1108

## Implementation

### Steps
Each step is a local rewrite applying De Morgan's law; behaviour is unchanged, so the build passes after each one.
1. `internal/ui/dashboard_jobs.go:58`: `if !(ps[0].Any || ps[1].Any || ps[2].Any || ps[3].Any)` becomes `if !ps[0].Any && !ps[1].Any && !ps[2].Any && !ps[3].Any`.
2. `internal/ui/detail_layout_test.go:114`: `!(i1 > 0 && i1 < i2 && i2 < i3)` becomes `i1 <= 0 || i1 >= i2 || i2 >= i3`.
3. `internal/ui/header.go:180`: `ard && !(f == 0 && w >= hdrArdMin)` becomes `ard && (f != 0 || w < hdrArdMin)`.
4. `internal/ui/logmarks_test.go:64`: `!(i < j && j < k)` becomes `i >= j || j >= k`.
5. `internal/ui/masterdetail.go:75`: `!(strings.Contains(v, "UTF-8") || strings.Contains(v, "UTF8"))` becomes `!strings.Contains(v, "UTF-8") && !strings.Contains(v, "UTF8")`.
6. `internal/ui/stages_test.go:635`: `y < 0 || s < 0 || tr < 0 || !(y < s && s < tr)` becomes `y < 0 || s < 0 || tr < 0 || y >= s || s >= tr`.
7. Run `golangci-lint run ./internal/ui/...` (or `make lint`) and confirm no QF1001 in internal/ui. Do not touch other packages (covered by other issues).

### Network inputs
None.

### Test plan
- No new tests; the existing `internal/ui` tests cover these paths (dashboard jobs, header layout, master/detail UTF-8 detection, and the three edited tests, which must still pass).
- Command: `make lint test` (or `go test ./internal/ui/...`).
- Edge case: the header.go and stages_test.go rewrites invert comparisons, so check the operators (`!=`, `<`, `>=`) carefully. Integer and bool operands only, so there are no NaN concerns.

### Risk
Low. Pure boolean refactors in non-protected, non-public code, with no migrations, security-sensitive code or concurrency. Issues touching go.mod and internal/ui (#1097, #1098) and #1068 may edit nearby files but not these lines.

### Size
S (about 12 changed lines). Files: internal/ui/dashboard_jobs.go, detail_layout_test.go, header.go, logmarks_test.go, masterdetail.go, stages_test.go.
