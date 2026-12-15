# Plan for #1102

## Implementation

### Steps
1. `internal/closeout/plan_test.go` lines 149, 152, 159: rewrite `A && !(len(x) == 0 && len(y) == 0)` as `A && (len(x) != 0 || len(y) != 0)` for the `gn`/`tc.now`, `gd`/`tc.deferred` and `got`/`tc.skipped` checks. Same behaviour; clears QF1001.
2. `internal/closeout/rolefile.go` line 365: `!(j.Stage == StageTriage && j.Role == "engineer")` becomes `(j.Stage != StageTriage || j.Role != "engineer")`. Line 368 is the same with `rf.BlockedBy`. Line 374: `!(j.Stage == StageTriage && j.Role == "lead")` becomes `(j.Stage != StageTriage || j.Role != "lead")`.
3. `rolefile.go` line 520: `!(f.name == "verify" && r.Verify == nil)` becomes `(f.name != "verify" || r.Verify != nil)`.
4. `rolefile.go` line 620: `!(c >= '0' && c <= '9' || c >= 'a' && c <= 'f')` becomes `(c < '0' || c > '9') && (c < 'a' || c > 'f')`.
5. Run `gofmt`, then `make lint test`. Check that lint no longer reports QF1001 in internal/closeout.

### Network inputs
None.

### Test plan
- Existing tests in `internal/closeout` (`go test ./internal/closeout/`) cover these conditions: the plan_test.go table cases and the rolefile validation tests. No new tests are needed because the rewrites are pure boolean equivalences.
- Edge case: the hex-digit check at line 620 must still reject uppercase and non-hex characters. Run the existing rolefile tests to confirm.
- Run `make lint test`.

### Risk
Low. Behaviour-preserving boolean rewrites in non-protected paths. No public interface, migration or concurrency impact.

### Size
S. Files: `internal/closeout/plan_test.go`, `internal/closeout/rolefile.go`.
