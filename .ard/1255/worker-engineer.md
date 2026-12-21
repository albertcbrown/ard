---
role: engineer
status: done
attempt: 1
---
`ard init` now detects the repository's test command from root marker files and writes it as `tests:` for `workers/engineer`. For a tree without a root `go.mod` it does not write the Go-only roles (lint, missing-tests, docs), per the maintainer decision on the issue, and it prints a summary of both.

## Changes
- `internal/initcmd/detect.go` (new): `detect` (Makefile, go.mod, package.json, Python markers, Cargo.toml; root only, nothing executed), `prepare` (renders the starter for the tree), `renderConfig`, `printDetected`.
- `local.go`, `initcmd.go`: call `prepare`, print the summary (also in `--dry-run` and the "nothing to propose" path), export the marker files from main in `--pr` mode, and keep skipped roles out of `Dropped`.
- `body.go`: PR body lists the detected tests and skipped roles.
- Re-run: when main has a `config.yaml`, its `tests:` value is carried into the render, so an unedited file is never rewritten and an edited one stays left alone through the existing lock logic.
- Docs: `docs/proposal.md`, `docs/site/getting-started.md`, `docs/runbooks/onboard-repo.md`.

## Testing
`make lint test` passes. Added `detect_test.go` (table for every toolchain, nothing detected, Makefile precedence, malformed package.json; rendered config loads; skipped roles; re-run and edited-config cases) and `TestLocalNonGoTree` (dry-run output, no lint role written). The shared test harness now seeds a `go.mod` on main so existing tests still see the full starter; `TestInitOpensPR` and the lock re-run test were adjusted for that.

## Open issues
- Only a root `go.mod` counts, in both modes; Go in a subdirectory only gets the Go scanners skipped.
- A repository that adds a root `go.mod` later gets the Go roles on the next init.
