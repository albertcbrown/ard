# Plan for #1137

## Implementation

### Steps
1. `internal/scanner/stale/stale_test.go` line 215, in `racer.GetIssue`: change `r.Fake.AddLabels(ctx, n, r.label)` to `r.AddLabels(ctx, n, r.label)`. `AddLabels` is promoted from the embedded `*fake.Fake`; this clears QF1008. Leave line 216 (`r.Fake.GetIssue`) as is: `r.GetIssue` would recurse into the override.

### Network inputs
None.

### Test plan
- Existing `TestRunRaceWithClaim` in `internal/scanner/stale/stale_test.go` must still pass (the racer still adds the label before the re-fetch).
- Run `go test ./internal/scanner/stale/` then `make lint test`. Lint must report no QF1008 for this file.

### Risk
Low. Test-only, one line, no public interface or protected path touched.

### Size
S. Files: `internal/scanner/stale/stale_test.go`.
