# Plan for #1450

## Implementation

### Steps
1. `go.mod` (line 8): change `charm.land/bubbletea/v2 v2.4.2` to `v2.5.0` by running `go get charm.land/bubbletea/v2@v2.5.0` then `go mod tidy`. This also updates `go.sum`. Reason: the lts scanner reports the direct dependency one minor behind. Transitive minimums (`charmbracelet/ultraviolet`, `x/ansi`, `colorprofile`) may move; keep what tidy produces and note it in the PR. Do not otherwise bump `lipgloss` or `x/ansi`.
2. Read the v2.5.0 release notes and look for behaviour changes that affect `internal/ui` (the only consumer: `tea.Model`, key and mouse messages, `View` construction). Adjust `internal/ui` only if the build or tests need it.
3. Run `make lint test` and `make build` (CGO_ENABLED=0).
4. Confirm `git diff --stat` shows only `go.mod` and `go.sum` unless step 2 required a change.

### Network inputs
None. The module download goes through the go toolchain and is checked against the Go checksum database. The worker role has network: true, and no repository file is fetched.

### Test plan
- Existing suite: `make lint test`. The `internal/ui` tests must pass unchanged.
- Build check: `make build` succeeds.
- Edge case: `go mod tidy` leaves no unrelated version changes.
- Failure case: if `internal/ui` breaks, stop and report the break instead of patching around it.
- Manual: a quick look at the `ard serve` command center after the upgrade, noted in the PR.

### Risk
Low. Minor bump of one dependency used only by the `ard serve` TUI. No protected paths, public interface, migration, security or concurrency impact. Overlap: #1424 and #1418 edit `internal/ui`, but only if this bump forces changes there.

### Size
S. Files touched: `go.mod`, `go.sum`.
