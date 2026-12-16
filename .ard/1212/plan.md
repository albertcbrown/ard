# Plan for #1212

## Implementation

### Steps
1. `go.mod` (line 20): run `go get golang.org/x/tools@v0.54.0` so the require line becomes `golang.org/x/tools v0.54.0`. Reason: the scanner finding. Check that the `go 1.27` directive is not raised by the bump; if the tool rewrites it, stop and report it.
2. `go.mod` / `go.sum`: run `go mod tidy`. Indirect requirements (`golang.org/x/mod`, `golang.org/x/sync`, lines 52-53) may move; accept only changes the tidy produces. `go.sum` replaces the `golang.org/x/tools v0.52.0` lines (113-114) with v0.54.0 hashes. These come from the Go checksum database, not hand-written.
3. `internal/effects/archtest/arch_test.go`: the only importer of `golang.org/x/tools`. Change it only if v0.54.0 breaks its build (for example a changed `go/packages` API). Make the smallest fix.
4. Run `make lint test`, and `go mod verify`.

### Network inputs
None as repository files. The worker role (engineer, network: true) fetches `golang.org/x/tools@v0.54.0` through the Go module proxy with `go get`. Go verifies it against the checksum database and records the hashes in `go.sum`.

### Test plan
- `go test ./internal/effects/archtest/...`: the architecture test builds and passes on v0.54.0.
- `make lint test`: the full suite passes.
- `go mod tidy` leaves no further diff, and `go mod verify` reports all modules verified.
- Failure case: if the architecture test fails to compile on the new API, fix it in step 3. If it fails on a real rule violation, report it and do not weaken the rule.

### Risk
Low. The module is used only by the architecture test (see TECH_STACK.md) and not at runtime. Neither go.mod nor go.sum is in merge.protected_paths. Other open dependency issues (#1208 to #1211) also edit go.mod and go.sum, so merges may conflict. They should land one at a time, and this branch may need a rebase and `go mod tidy`.

### Size
S. Files: `go.mod`, `go.sum`, and possibly `internal/effects/archtest/arch_test.go`.
