# Plan for #1134

## Implementation

### Steps
1. `internal/committer/protected_test.go` line 87 (in `TestProtectedBranchLaneNoRetry`): change `g.Effects = c.env.live()` to `g.Effects = c.live()`. `codeEnv` (code_test.go:106) embeds `*env`, so the promoted method `(*env).live` (committer_test.go:47) is reachable directly; this clears staticcheck QF1008.
2. `internal/committer/transient_test.go` line 146 (in `TestTransientCodeLane`): change `f.Effects = c.env.live()` to `f.Effects = c.live()`, same reason.
3. Run `make lint test` (or `golangci-lint run ./internal/committer/...` and `go test ./internal/committer/...`) and confirm both QF1008 findings are gone with no new ones.

### Network inputs
None.

### Test plan
- No new tests: behaviour is unchanged. Existing `TestProtectedBranchLaneNoRetry` (protected_test.go) and `TestTransientCodeLane` (transient_test.go) must still pass.
- Command: `go test ./internal/committer/...`, then `make lint test`.
- Edge case: `codeEnv` has no `live` method of its own, so `c.live()` resolves to `env.live`; a compile error would show otherwise.

### Risk
Low. Test-only, two lines, no public interfaces, protected paths, migrations or concurrency involved.

### Size
S. Files: internal/committer/protected_test.go, internal/committer/transient_test.go (2 changed lines).
