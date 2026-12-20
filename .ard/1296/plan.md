# Plan for #1296

## Implementation

### Steps
1. In the repo root run `CGO_ENABLED=0 go get modernc.org/sqlite@v1.64.0`. This edits `go.mod` (line `modernc.org/sqlite v1.62.0`) and `go.sum`, and may bump indirect requirements such as `modernc.org/libc` (currently v1.80.1) that the new version needs.
2. Run `go mod tidy`, then `git diff go.mod go.sum` to confirm that only sqlite and its indirect dependencies (libc, mathutil, memory and similar) changed. The `go` directive must not change, and no other direct dependency may move. #1295 also edits these files, so a rebase conflict in go.mod/go.sum is possible. Resolve it by keeping both bumps and re-running `go mod tidy`.
3. Check the sqlite release notes between v1.62.0 and v1.64.0 for behaviour changes (bundled SQLite version, pragma or driver-name changes). Then grep the Go code that opens databases (`sql.Open("sqlite"` in `internal/state` and `internal/state/scannerdb`) and confirm the DSN pragmas still work. Change code only if something broke.
4. Run `make lint test` and `CGO_ENABLED=0 make build`. Fix only breakage caused by the bump.

### Network inputs
None. The worker (engineer, network: true) fetches the module through `go get`, and `go.sum` is written and verified by the Go toolchain against the module proxy and checksum database. No file is vendored or landed at a path.

### Test plan
- Existing suite: `make lint test`. The state tests in `internal/state/...` and `internal/state/scannerdb/...` exercise open, migrate, read and write on the new driver.
- Build with `CGO_ENABLED=0 make build` to prove the dependency is still pure Go.
- Failure case: if a migration or pragma test fails, read the sqlite changelog and adjust the DSN. Do not pin back silently.
- No new tests are needed.

### Risk
Low. This is a minor-version bump of a pure-Go driver within v1. The risk is a bundled SQLite behaviour change affecting the controller and scanner state databases, and the test suite covers those. `go.mod` and `go.sum` are not in merge.protected_paths. There are no migrations and no public interface changes.

### Size
S (a few lines in go.mod and go.sum, about 20 to 40 changed lines). Files: `go.mod`, `go.sum`.
