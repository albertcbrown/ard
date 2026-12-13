---
role: engineer
status: done
attempt: 1
---
Adds the Rust (Cargo) stage of the lts scanner's outdated-direct-dependencies check: Cargo.toml/Cargo.lock are read through yq and latest versions come from the crates.io sparse index; `cargo` never runs.

## Changes
- `scanners/lts/cargodeps.jq`, `cargo.jq` (new) and `scan` (Cargo.toml discovery, yq check, index fetch step, header docs); `Dockerfile` comment only.
- Fixtures under `testdata/lts/cargo/` and `testdata/lts/crates/`, plus `CAPTURE.md` and `regen.sh`.
- `lts_test.go`: fake index curl arm, golden tests, scan-level Rust tests. `roles_test.go`: embedded file lists.
- `docs/proposal.md`: lts table row and paragraph.
- `internal/initcmd/initcmd_test.go`: starter tree list now includes `cargo.jq` and `cargodeps.jq` (fix-round change).

## Testing
The previous `make lint test` run failed only in `TestInitOpensPR`: its expected starter tree lacked the two new embedded role files. I added them to the list; `go test ./internal/initcmd/` now passes. The other packages passed in the failed run, including `internal/roles`.

## Open issues
- `go vet` printed a parse error for `internal/roles/testdata/docs/skips/src/_x.go`. That is an existing fixture this change doesn't touch.
- The crates.io index publishes no checksum, so the fixtures have none; they are trimmed to name, vers and yanked.
- Sibling lts issues edit the same files, so expect merge conflicts.
