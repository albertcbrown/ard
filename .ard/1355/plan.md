# Plan for #1355

## Implementation

### Steps
1. `go.mod` line 7: change `charm.land/lipgloss/v2 v2.1.1` to `v2.1.2`. Run `go get charm.land/lipgloss/v2@v2.1.2` then `go mod tidy`, which also updates the two lipgloss lines in `go.sum` and any indirect requirements. Reason: the scanner reports the dependency one patch release behind.
2. Run `make lint test` and confirm both pass.

### Network inputs
Go module `charm.land/lipgloss/v2` at v2.1.2, fetched via the Go module proxy by `go get`. The go.sum hashes come from the Go checksum database (`sum.golang.org`), not from a file I read. Landing path: `go.mod` and `go.sum`. Provider: worker (engineer has network: true). No standalone file is placed in the repository.

### Test plan
- Existing suite: `make lint test`, which must pass unchanged.
- Check `git diff --stat` touches only `go.mod` and `go.sum`.
- Failure case: if the build breaks on a lipgloss API change, stop and report. No change is expected for a patch release.

### Risk
Low. Patch release of a direct dependency. No protected paths are touched, assuming `go.mod` and `go.sum` are not listed in merge.protected_paths. Issues #1351 and #1356 also edit go.mod and go.sum, so merge one at a time.

### Size
S. Files: `go.mod`, `go.sum`.
