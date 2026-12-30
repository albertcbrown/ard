# Plan for #1367

## Implementation

### Steps
1. `go.mod` line 10: change `github.com/charmbracelet/x/ansi v0.12.3` to `v0.12.4`, by running `go get github.com/charmbracelet/x/ansi@v0.12.4` then `go mod tidy`. This also updates `go.sum` (replaces the two v0.12.3 lines with v0.12.4 h1 and go.mod hashes, from the Go checksum database). Check that no other requirement changes; if tidy moves unrelated modules, revert those.
2. Run `go build ./...` and `make lint test`. No Go source changes are expected (patch release).

### Network inputs
- Go module `github.com/charmbracelet/x/ansi` at `v0.12.4`.
  - URL: https://proxy.golang.org/github.com/charmbracelet/x/ansi/@v/v0.12.4.zip
  - Verification: Go checksum database, https://sum.golang.org/lookup/github.com/charmbracelet/x/ansi@v0.12.4 (done by the go tool; do not hand-write hashes).
  - Landing path: go.mod and go.sum (module cache is not committed).
  - Provider: worker (engineer, network: true).

### Test plan
- `go build ./...` succeeds with v0.12.4.
- `make lint test` passes (covers `internal/ui`, the user of the module).
- `go mod verify` passes; `go.sum` contains v0.12.4 lines and no v0.12.3 lines.
- Failure case: if tidy changes other modules, keep only the ansi bump.

### Risk
Low. A patch bump of a direct dependency used by the `ard serve` UI. go.mod and go.sum are not in merge.protected_paths; no interface or migration changes. Textual conflicts in go.mod and go.sum are possible with #1366 (bubbletea bump); whichever merges later may need a rebase.

### Size
S. Files: go.mod, go.sum.
