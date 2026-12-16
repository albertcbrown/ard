# Plan for #1209

## Implementation

### Steps
1. In `go.mod` (line 10), change `github.com/charmbracelet/x/ansi v0.12.0` to `v0.12.1`, by running `go get github.com/charmbracelet/x/ansi@v0.12.1` and then `go mod tidy`. This updates `go.sum` (lines 19-20 hold the old hashes) with hashes from the Go module proxy and checksum database. Do not edit the hashes by hand.
2. Check that `git diff --stat` shows only `go.mod` and `go.sum`. If tidy moves other requirements (for example the indirect `ultraviolet` or `colorprofile`), keep the moves that v0.12.1 requires and revert the rest.
3. Run `make lint test` and `make build`. No source change is expected, since this is a patch release.

### Network inputs
Go module `github.com/charmbracelet/x/ansi` at v0.12.1. The worker fetches it through the Go toolchain (`go get`) from the module proxy, and the Go checksum database (sum.golang.org) verifies it. The landing paths are `go.mod` and `go.sum`. The provider is the worker (role engineer, network: true). No file is downloaded by hand.

### Test plan
- Existing suite: `make lint test` must pass. The `internal/ui` package is the main consumer, so check it first.
- `go build ./...` and `go mod verify` succeed.
- Failure case: if tests in `internal/ui` fail on rendering or width output, report it and do not patch around it.

### Risk
Low. This is a patch bump of a direct dependency used only by the command-center UI. `go.mod` and `go.sum` are not in the protected paths. The sibling dependency issues #1208, #1210, #1211 and #1212 also edit `go.mod` and `go.sum`, so the PR may need a rebase.

### Size
S, under 50 changed lines. Files: `go.mod`, `go.sum`.
