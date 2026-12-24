# Plan for #1328

## Implementation

### Steps
1. Add `internal/triagelevel/triagelevel_test.go` (new, `package triagelevel`, stdlib `testing` only). No production code changes. If the file already exists on the branch (issue #1329 adds tests for `ValidArea` in the same file), add to it rather than overwrite.
2. `TestSizeRank`: table-driven over `Sizes`: "S"=0, "M"=1, "L"=2, "XL"=3; unknown ("", "s", "XXL", " M") = -1.
3. `TestRiskRank`: table-driven: "low"=0, "medium"=1, "high"=2; unknown ("", "Low", "critical") = -1.
4. `TestIsEscalation`: `ReasonSize`, `ReasonRisk`, `ReasonArea`, `ReasonNoSizeRisk` give true; "", "other", "Size" give false.
5. Optionally assert ranks are strictly increasing along `Sizes` and `Risks`, so reordering the lists is caught.

### Network inputs
None.

### Test plan
- Cases are those listed in steps 2-5, in `internal/triagelevel/triagelevel_test.go`; each test calls the function by name.
- Run: `go test ./internal/triagelevel/`, then `make lint test`.
- Edge cases: empty string, wrong case, whitespace. Failure cases: unknown values return -1 or false.

### Risk
Low. Test-only change, no public interface, protected path, migration or concurrency involved. The only friction is a possible merge conflict with #1329 on the same new file.

### Size
S. Files touched: `internal/triagelevel/triagelevel_test.go` (new).
