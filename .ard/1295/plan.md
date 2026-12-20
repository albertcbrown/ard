# Plan for #1295

## Implementation

### Steps
1. In `go.mod` (line 6), bump `charm.land/bubbletea/v2` from `v2.3.0` to `v2.4.1` with `go get charm.land/bubbletea/v2@v2.4.1`, then `go mod tidy`. This rewrites `go.mod` and `go.sum`; the go tool checks hashes against the Go checksum database. Do not edit go.sum by hand. Indirect charmbracelet modules (`ultraviolet`, `colorprofile`, `x/*`) may move; accept that and note it in the PR.
2. Check `git diff --stat` shows only `go.mod` and `go.sum` (plus `internal/ui` only if step 3 needs it).
3. Run `make build`, then `make lint test`. bubbletea is imported across `internal/ui` and its tests. If the release changes a key, mouse or message type, make the smallest fix in `internal/ui`; skim the v2.4.0 and v2.4.1 release notes for such changes.

### Network inputs
None. The module is fetched by the go tool through the module proxy and verified against the Go checksum database, run by the worker role (engineer, network: true). No file is landed by hand.

### Test plan
- Existing suite: `make lint test`, including all `internal/ui` tests (key handling, layout, dashboard, issue list). Expected: all pass unchanged.
- Build: `make build` (`CGO_ENABLED=0`). Expected: succeeds.
- Failure case: if key or render tests change behaviour, fix the code for the new API or report the difference; do not loosen assertions.
- No new tests needed.

### Risk
Low. Minor bump of a direct dependency that drives the TUI, so key or mouse behaviour changes are possible. No protected paths touched. #1296 (sqlite bump) also edits go.mod and go.sum; land them one after the other and rebase to resolve go.sum.

### Size
S if no code change is needed (files: `go.mod`, `go.sum`); up to M if `internal/ui` needs API fixes.
