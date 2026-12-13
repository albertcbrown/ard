---
role: engineer
status: done
attempt: 1
---
Adds an outdated-direct-dependency check for Go modules to the built-in lts scanner, with a shared finding builder (outdated.jq) and a go list parser (gomod.jq), fail-closed on any go list failure. The earlier run failed because the init test's expected file list did not include the two new scanner files; that is now fixed.

## Changes
- internal/roles/scanners/lts/: `outdated.jq` (shared findings: fingerprint, group, title, severity low/medium), `gomod.jq` (go list -json parser), `scan` (per go.mod directory `go list -u -m -json all` with caches in the mktemp dir, fail closed), Dockerfile comment.
- internal/roles/lts_test.go, internal/roles/testdata/lts/golist/, CAPTURE.md: fixture-based tests with a fake `go`.
- docs/proposal.md: lts table row and scanner paragraph.
- internal/initcmd/initcmd_test.go: expected built-in file list now includes `lts/gomod.jq` and `lts/outdated.jq`.

## Testing
`make lint test` failed only in TestInitOpensPR (expected tree lacked the new lts files). Added them to the list; `go test ./internal/initcmd` and `./internal/roles` now pass. I did not rerun the full suite.

## Open issues
- `go vet` prints a parse error for internal/roles/testdata/docs/skips/src/_x.go in the earlier log; it is a pre-existing testdata file unrelated to this change.
- `.ard/config.yaml` sets `group_size: 1` for lts, and the live copy `.ard/scanners/lts/` needs a maintainer copy after merge.
