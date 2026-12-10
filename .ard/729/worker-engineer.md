---
role: engineer
status: done
attempt: 1
---
Adds a read-only config screen (key `c`) to the command center and a `host` header badge, and removes the standing host-mode warning from Needs you / Do next. This round fixes the review findings on scrolling and help-screen fit.

## Changes
- snapshot: `Config` view type, `Sources.Info`, and `host-untrusted` no longer in `NeedsYou`; `Config.HostUntrusted` and the reach text feed the screen and badge.
- servecmd: builds the plain config view (credential names only).
- ui: config screen, `c` toggle from every view, `host` badge, updated footers and help, goldens.
- docs/proposal.md: command-center section documents `c`, the badge and the change.

## Testing
`go test ./internal/snapshot ./internal/ui ./internal/servecmd` passes. Goldens regenerated. New tests: scroll clamp (200 `j` then one `k` moves the view) and a Docker-mode role Host-flag case.

## Review findings
- internal/ui/keys.go:46 fixed: `j` now clamps to `cfgMaxTop()` in the key handler.
- internal/ui/view.go:290 fixed: merged the two Views rows into one and shortened the `c` row, so the help screen shows every row again at 80x24 and 120x40.
- internal/snapshot/config.go:416 fixed: added `TestConfigViewDockerRoleHost` covering the `ReadsUntrusted` exception.

## Open issues
- `make lint` reportedly fails on an untouched testdata file (`internal/roles/testdata/docs/skips/src/_x.go`); I did not run it or change that file.
