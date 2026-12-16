# Plan for #1208

## Implementation

### Steps
1. `go.mod` (line 8): change `github.com/bmatcuk/doublestar/v4 v4.10.4` to `v4.10.7`, by running `go get github.com/bmatcuk/doublestar/v4@v4.10.7` (network: true for the worker). Reason: the scanner finding.
2. `go.sum` (lines 11-12): let `go mod tidy` replace the v4.10.4 hashes with the v4.10.7 `h1:` and `/go.mod h1:` entries. Do not hand-write hashes; they come from the Go checksum database via the go tool.
3. Run `make build lint test`. Doublestar is used only in `internal/config/types.go` and `internal/config/protected.go`; a patch release should need no code change. If a behavior change breaks the glob tests, report it rather than patching around it.

### Network inputs
None. The Go module download is made by `go get` in the worker, which has network, and the Go checksum database verifies it. No file is landed outside go.mod and go.sum.

### Test plan
- Existing tests in `internal/config` (protected path matching and config loading) must pass unchanged. Command: `make test`, plus `make lint`.
- Check that `git diff --stat` shows only go.mod and go.sum.
- Check that `go mod verify` succeeds.
- Edge case: protected-path globs such as `**/CODEOWNERS` still match as before.
- Failure case: if `go get` cannot reach the network or v4.10.7 is missing, stop and report.

### Risk
Low. This is a patch-level bump of a pure-Go dependency with no CGO. The code touching it is the protected-path matcher in `internal/config`, which is security-relevant, so the test run matters. go.mod and go.sum are not in merge.protected_paths. Sibling issues 1209 to 1212 also edit go.mod and go.sum, so rebasing may be needed.

### Size
S. Files: go.mod, go.sum.
