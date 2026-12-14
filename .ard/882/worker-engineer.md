---
role: engineer
status: done
attempt: 1
---
Adds the Rust (Cargo) stage of the lts scanner's outdated-direct-dependency check: it reads Cargo.toml and Cargo.lock with yq, looks up releases in the crates.io sparse index, and reports outdated crates, failing closed on any index problem. This round fixes the choice of the current version from Cargo.lock for 0.x requirements.

## Changes
- `scanners/lts/cargodeps.jq`: current is now picked from lock entries matching the first comparator under Cargo's caret rule (same major; for 0.x also the same minor; for 0.0.x the same patch). With no matching lock entry it falls back to the requirement text instead of an unrelated version.
- `scanners/lts/cargo.jq`, `scan`, `Dockerfile` comment, `docs/proposal.md`: the Cargo stage as planned (unchanged this round).
- Fixtures: crates.io index captures, hand-written Cargo manifests, CAPTURE.md and regen.sh. `single.Cargo.lock` now also holds rand 0.7.3 beside 0.8.5.
- `lts_test.go`: new golden case for a lock with two 0.x versions; the workspace scan expectation for member rand is now 0.7.3 (it encoded the bug as 0.8.5).

## Testing
`go test ./internal/roles/ -run 'Lts|Roles'` passes. A full `go test ./internal/roles/` hit my tool timeout, so it was not run to completion.

## Review findings
- `cargodeps.jq` line 52 (blocking): fixed: 0.x requirements now also match the minor (and patch for 0.0.x); golden case added.
- `cargodeps.jq` line 54 (low): fixed: no matching lock entry now falls back to the requirement text.

## Open issues
- The crates.io index publishes no checksum, so the fixtures are unverified against a publisher file (recorded in CAPTURE.md).
