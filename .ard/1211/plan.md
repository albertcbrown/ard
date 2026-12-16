# Plan for #1211

## Implementation

### Steps
1. In `go.mod` (line 18), change `golang.org/x/sys v0.50.0` to `v0.51.0` by running `go get golang.org/x/sys@v0.51.0`. This is a direct dependency, so keep it in the direct `require` block.
2. Run `go mod tidy` to update `go.sum`. The `v0.50.0` pair of lines (109-110) is replaced by `v0.51.0` lines, and the checksums come from the Go module proxy and sumdb. Do not hand-write checksums.
3. Check that the diff touches only `go.mod` and `go.sum`, and that `go mod tidy` did not move or bump other modules. If it did, revert those changes.
4. Run `make build lint test`.

### Network inputs
None. The Go toolchain fetches the module through the proxy and verifies it against sumdb, and the worker role (engineer, network: true) runs it. No file is landed by hand.

### Test plan
- Existing suite: `make test`. Expected result: it passes unchanged.
- Build: `make build` with `CGO_ENABLED=0`. Expected result: it succeeds.
- Lint: `make lint`. Expected result: it passes.
- Check: `go mod verify` and `go list -m golang.org/x/sys` print `v0.51.0`.
- Failure case: if the build or a test fails because of the bump, report it and don't patch around it.

### Risk
Low. This is a minor bump of an indirect-use library, and no code changes. `go.mod` and `go.sum` are not known to be protected paths, but the worker should check `merge.protected_paths` in `.ard/config.yaml`. Open PRs #1208, #1209 and #1210 also edit `go.mod` and `go.sum`, so expect rebase conflicts. Resolve them by re-running `go mod tidy`.

### Size
S. Files touched: `go.mod`, `go.sum`.
