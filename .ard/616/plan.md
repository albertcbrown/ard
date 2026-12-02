# Plan for #616

## Implementation

### Steps
1. Edit `internal/github/fake/fake_test.go` (package `fake_test`, which already imports `clienttest`, `github` and `fake`; add `time` to the imports). The change is test-only. The suite option constructors are exported from `internal/github/clienttest/suite.go` and must stay untouched.
2. Add `TestConformanceEventualConsistency`. It calls `clienttest.Run(t, func(t *testing.T) github.Client { return fake.New() }, clienttest.WithEventualConsistency(time.Second, 10*time.Millisecond), <same WithPR option as TestConformance>)`. To avoid duplicating the PR seeding closure, extract a package-level helper `seedPR(t *testing.T, c github.Client) (int, string)` (new) and reuse it from `TestConformance`. WithPR is needed so `IssuesAndPRsShareNumbers` and `MergeClosesLinkedIssue` run the settle/every loops. The fake closes linked issues on merge. If `MergeClosesLinkedIssue` does not, keep the option but drop WithPR from this test.
3. Add `TestConformanceRequiredCheck`. Its newClient returns `f := fake.New(); f.SetRequiredChecks("main", github.RequiredCheck{Context: "ci"}); return f`, and it passes `clienttest.WithRequiredCheck("ci")`. This runs `RequiredChecksRead` with the check asserted as reported.
4. Add `TestConformanceRulesUnavailable`. Its newClient returns a fake with `f.SetRulesUnavailable("main")`, and it passes `clienttest.WithRulesUnavailable()`. This asserts `Available` is false and `Checks` is empty.
5. Optionally add a negative sanity check: none needed, because `Run` takes a `*testing.T` and cannot be inverted cheaply.

### Network inputs
None.

### Test plan
- Command: `go test ./internal/github/... ` and then `make lint test`.
- `TestConformanceEventualConsistency` (fake_test.go): all list assertions pass with polling enabled, and the whole suite is green.
- `TestConformanceRequiredCheck` (fake_test.go): `RequiredChecksRead` finds "ci" in the result.
- `TestConformanceRulesUnavailable` (fake_test.go): `RequiredChecksRead` sees Available false.
- Edge case: the default `TestConformance` is unchanged and still passes (no option, so `requiredCheck` is empty).
- Confirm with `go test -coverpkg=./... -coverprofile=c.out ./internal/github/...` that lines 38-60 of suite.go are covered.

### Risk
Low. Test-only change in one package, with no public interface, migration, security or concurrency impact. No protected paths are touched.

### Size
S. Files touched: `internal/github/fake/fake_test.go`.
