# Plan for #1398

## Implementation

### Steps
1. `go.mod` line 3: change `go 1.27` to `go 1.27.5`. Reason: the advisory is fixed in Go 1.27.5, and the bare `1.27` directive lets a 1.27.4 toolchain build the module. Do not add a `toolchain` line (none exists today). `go-version-file: go.mod` in `.github/workflows/ci.yml`, `docs.yml` and `release.yml` then installs at least 1.27.5; those files need no edit.
2. Run `go mod tidy` and confirm `go.sum` and the requires are unchanged.
3. Run `govulncheck ./...` (if installed) and confirm the stdlib findings for CVE-2026-97047 are gone. If the sibling stdlib issues (#1397, #1399, #1400, #1401, #1402) name a fix newer than 1.27.5, set the directive to the highest fixed patch release instead and say so in the PR.

### Network inputs
None.

### Test plan
- No new test code. Command: `make lint test` (also `make test-race` if time allows).
- Check: `go build ./...` passes with `go 1.27.5`; `go version` is 1.27.5 or newer (the local one is 1.27.5).
- Check: `govulncheck ./...` no longer reports GO-2026-7052.
- Failure case: if a toolchain older than 1.27.5 is in use, Go tries to download one. Report it and do not work around it.

### Risk
Low. One-line patch-level toolchain bump, no API change. go.mod is not in merge.protected_paths. CI and release use go-version-file, so they follow automatically. Lockstep conflict risk with the five sibling stdlib issues, which edit the same line.

### Size
S. Files touched: `go.mod`.
