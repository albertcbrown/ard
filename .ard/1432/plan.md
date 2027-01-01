# Plan for #1432

## Implementation

### Steps
1. In the repository root run `go get github.com/shirou/gopsutil/v4@v4.26.12`. This changes the require line at go.mod:15 from v4.26.11 to v4.26.12 and updates go.sum. The worker has network access; go.sum hashes come from the Go module proxy and checksum database.
2. Run `go mod tidy` so go.sum and any indirect requirements match. Check that `git diff` touches only go.mod and go.sum, and that any indirect bumps are patch-level. If the release raises the `go` directive or needs a new direct dependency, stop and report it.
3. Run `go build ./...` and then `make lint test`.

### Network inputs
None. The module is fetched by `go get` through the Go module proxy and verified by go.sum and the checksum database. No file is landed by hand.

### Test plan
- Existing tests, run with `make lint test` (no new tests). `go build ./...` must pass with the new version.
- Failure case: if the upgrade changes an API that is used, the build fails. Fix the call sites only if the change is trivial, otherwise report it.
- Edge case: confirm `go mod verify` passes and `go.mod` still pins `CGO_ENABLED=0`-compatible code. gopsutil must still build without cgo.

### Risk
Low. A patch-level bump of one direct dependency touches neither protected paths nor public interfaces. Other open issues that edit go.mod may cause a small go.mod/go.sum merge conflict.

### Size
S. Files touched: go.mod, go.sum.
