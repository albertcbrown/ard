# Plan for #1210

## Implementation

### Steps
1. `go.mod` (line 17): run `go get github.com/spf13/pflag@v1.1.0`, which changes the require line from v1.0.9 to v1.1.0. Reason: the scanner finding. `go.sum` is updated by the go tool from the module proxy and checked against the Go checksum database; do not hand-edit it.
2. Run `go mod tidy` so `go.mod` and `go.sum` stay consistent; confirm the diff touches only pflag lines (and `go.sum` entries for it). If tidy changes other modules, revert those changes, since sibling bumps (#1208, #1209, #1211, #1212) cover them.
3. Read the pflag v1.1.0 release notes. Check the only importer, `internal/cli/commands.go`, for any use of changed or removed APIs, and fix compile errors minimally.
4. Run `make lint test`. Also compare `go run ./cmd/ard --help` and one subcommand's `--help` before and after the bump; the output should be unchanged. If flag parsing or help output changes in a way users can see, stop and report it for a maintainer decision.

### Network inputs
None. The go tool fetches the module from the module proxy during `go get` and verifies it against the checksum database. The worker role has network: true.

### Test plan
- Existing suite via `make lint test` (`go vet`, `gofmt -l`, `go test ./...`). Expected: pass.
- Help-output comparison from step 4 (manual check: same text before and after).
- Failure case: a compile error in `internal/cli/commands.go` means a pflag API changed. Fix it, or report it if the fix is non-trivial.
- Edge case: confirm `go.sum` has no unrelated changes.

### Risk
Low. It is a minor-version bump of a flag library used by the CLI (`internal/cli`). There are no protected paths, migrations, security-sensitive code or concurrency. The diff may conflict with #1208, #1209, #1211 and #1212, which also edit `go.mod` and `go.sum`, so a rebase may be needed.

### Size
S. Files: `go.mod`, `go.sum`, and `internal/cli/commands.go` only if the API changed.
