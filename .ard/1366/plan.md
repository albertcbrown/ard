# Plan for #1366

## Implementation

### Steps
1. `go.mod` (line 6): change `charm.land/bubbletea/v2 v2.4.1` to `v2.4.2`, by running `go get charm.land/bubbletea/v2@v2.4.2` and then `go mod tidy`. This also updates `go.sum`. Reason: the lts scanner reports the direct dependency one patch behind. Do not touch `github.com/charmbracelet/x/ansi` (#1367); if tidy raises it as a transitive minimum, keep the result and note it in the PR.
2. Run `make lint test`. The only consumer is the command-center TUI in `internal/ui`; fix any compile or test break there, which is not expected for a patch release.
3. Confirm `git diff --stat` shows only `go.mod` and `go.sum`.

### Network inputs
None. The Go module download goes through the go toolchain and is checked against the Go checksum database. The worker role has network: true, and no repository file is fetched.

### Test plan
- Existing suite: `make lint test`. The `internal/ui` tests must pass unchanged.
- Build check: `make build` succeeds (CGO_ENABLED=0).
- Edge case: `go mod tidy` leaves no unrelated version changes. Failure case: if the build breaks in `internal/ui`, stop and report it rather than patching around it.

### Risk
Low. Patch-level bump of one dependency used only by the `ard serve` TUI. No protected paths from merge.protected_paths are touched. No public interface, migration, security or concurrency impact. #1367 also edits go.mod and go.sum, so the later PR may need a rebase.

### Size
S. Files touched: `go.mod`, `go.sum`.
