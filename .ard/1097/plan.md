# Plan for #1097

## Implementation

### Steps
1. In `go.mod` (line 6), bump `charm.land/bubbletea/v2` from `v2.1.1` to `v2.3.0` with `go get charm.land/bubbletea/v2@v2.3.0`, then `go mod tidy`. This rewrites `go.mod` and `go.sum`; the go tool checks the hashes against the Go checksum database. Do not edit go.sum by hand. Indirect charmbracelet modules (`ultraviolet`, `colorprofile`, `x/*`) may move as bubbletea requirements; accept those and note them in the PR.
2. Check `git diff --stat` shows only `go.mod` and `go.sum`.
3. Run `make build`, then `make lint test`. bubbletea is imported by many files in `internal/ui` (for example `model.go`, `keys.go`, `issuelist.go`, `logtab.go`) and its tests. If a minor release changes a key, mouse or message type, make the smallest fix in `internal/ui`; skim the v2.2.0 and v2.3.0 release notes for such changes.

### Network inputs
None. The module is fetched by the go tool through the module proxy and verified against the Go checksum database, run by the worker role (engineer, network: true). No file is landed by hand.

### Test plan
- Existing suite: `make lint test`, including all `internal/ui` tests (key handling, layout, dashboard, issue list). Expected: all pass unchanged.
- Build: `make build` (`CGO_ENABLED=0`). Expected: succeeds.
- Failure case: if key or render tests change behaviour, fix the code for the new API or report the difference; do not loosen assertions.
- No new tests needed.

### Risk
Low to medium. Minor bump of a direct dependency that drives the whole TUI, so behaviour changes in key or mouse handling are possible. No protected paths touched. #1098 (lipgloss bump) also edits go.mod and go.sum; land them one after the other and rebase to resolve go.sum.

### Size
S if no code change is needed (files: `go.mod`, `go.sum`); up to M if `internal/ui` needs API fixes.
