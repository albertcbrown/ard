# Plan for #1210

## Implementation

### Steps
1. `go.mod` (line 17): run `go get github.com/spf13/pflag@v1.1.0`, changing the require line from v1.0.9 to v1.1.0. Reason: the scanner finding. `go.sum` is updated by the go tool (module proxy, checked against the Go checksum database); do not hand-edit it.
2. Run `go mod tidy`; confirm the diff touches only pflag lines in `go.mod` and `go.sum`. If tidy changes other modules, revert those, since sibling bumps (#1208, #1209, #1211, #1212) cover them.
3. Do not edit `internal/cli`. Earlier runs found `internal/cli/commands.go` compiles unchanged.
4. Help-output change is EXPECTED and ACCEPTED by a maintainer decision on this issue: bool flags print with a `[=true|false]` suffix (for example `--dry-run[=true|false]`) and the flag column is wider and re-aligned. Do NOT stop or report needs-human for this change. Do not add `NoOptDefVal` workarounds.
5. Search for docs or tests that quote full `--help` output with the old format (grep `docs/`, `README.md`, `internal/**/testdata`, `*_test.go` for `-h, --help` and `--dry-run  `). Triage found none: the existing `internal/cli` tests only assert substrings such as `Usage:`, `--loops` and `--dry-run`, and docs only mention flags in prose. Update any quote that turns up. Edit docs only if they are not under a protected path in `.ard/config.yaml` (CLAUDE.md is protected; leave it).
6. Run `make lint test`. Expected: pass. If a test fails only because of the new help format, update its expectation; any other failure, report.

### Network inputs
None. The go tool fetches the module from the module proxy during `go get` and verifies it against the checksum database. The worker role has network: true.

### Test plan
- Existing suite via `make lint test` (`go vet`, `gofmt -l`, `go test ./...`). Expected: pass.
- `internal/cli/cli_test.go` cases "--help" and the `serve --help` checks (substring asserts): still pass.
- Edge case: `go.sum` has no unrelated changes.
- Failure case: compile error in `internal/cli` means an API changed; fix minimally or report.

### Risk
Low. Minor bump of the flag library behind `internal/cli`; the only user-visible effect is the accepted help format. No protected paths, migrations, security code or concurrency. May conflict with #1208, #1209, #1211 and #1212 in `go.mod` and `go.sum`, so a rebase may be needed.

### Size
S. Files: `go.mod`, `go.sum`; test or doc files only if a quoted old help format is found.
