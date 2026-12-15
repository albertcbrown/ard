# Plan for #1098

## Implementation

### Steps
1. In `go.mod` (line 7), bump `charm.land/lipgloss/v2` from `v2.1.0` to `v2.1.1` by running `go get charm.land/lipgloss/v2@v2.1.1`, then `go mod tidy`. This updates `go.mod` and `go.sum` (the two v2.1.0 lines at go.sum:3-4 are replaced by v2.1.1 hashes written by the go tool and checked against the Go checksum database). Do not edit go.sum by hand.
2. Check `git diff --stat` shows only `go.mod` and `go.sum`. Any other module moved by tidy should be a lipgloss transitive dependency only; note it in the PR.
3. Run `make build` and `make lint test`. lipgloss is used by `internal/ui`; a patch release should need no code change.

### Network inputs
None. The Go module is fetched by the go tool through the module proxy, which verifies it against the Go checksum database, and the worker role (engineer, network: true) runs it. No file is landed by hand.

### Test plan
- Existing suite: `make lint test`, including the `internal/ui` tests. Expected: all pass, unchanged.
- Build: `make build`. Expected: succeeds with `CGO_ENABLED=0`.
- Failure case: if the `internal/ui` golden or render tests change, report the difference instead of updating the goldens.
- No new tests are needed.

### Risk
Low. This is a patch-level bump of a direct dependency used only for the TUI. No protected paths are touched. Issue 1097 (bubbletea bump) also edits go.mod and go.sum, so merge the two one after the other and rebase to resolve go.sum.

### Size
S. Files: `go.mod`, `go.sum`.
