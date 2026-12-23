# Plan for #1335

## Implementation

### Steps
1. In `go.mod` (line 10), change `github.com/charmbracelet/x/ansi v0.12.1` to `v0.12.2` by running `go get github.com/charmbracelet/x/ansi@v0.12.2` and then `go mod tidy`. This replaces the hashes in `go.sum` (lines 19-20) with ones from the Go module proxy and checksum database. Do not edit hashes by hand.
2. Check that `git diff --stat` shows only `go.mod` and `go.sum`. If tidy moves other requirements, keep only the moves v0.12.2 requires and revert the rest.
3. Run `make lint test` and `make build`. No source change is expected for a patch release.

### Network inputs
Go module `github.com/charmbracelet/x/ansi` at v0.12.2, fetched by the worker through `go get` from the Go module proxy and verified by the Go checksum database (sum.golang.org). Landing paths: `go.mod` and `go.sum`. Provider: worker (role engineer, network: true). No file is downloaded by hand.

### Test plan
- `make lint test` passes; `internal/ui` is the main consumer, so check it first.
- `go build ./...` and `go mod verify` succeed.
- Failure case: if `internal/ui` rendering or width tests fail, report it and do not patch around it.

### Risk
Low. Patch bump of a direct dependency used by the command-center UI. `go.mod` and `go.sum` are not protected paths. Open issue #1295 (bubbletea bump) also edits `go.mod` and `go.sum`, so the PR may need a rebase.

### Size
S, under 50 changed lines. Files: `go.mod`, `go.sum`.
