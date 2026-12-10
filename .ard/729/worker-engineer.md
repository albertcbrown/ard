---
role: engineer
status: done
attempt: 1
---
Adds a read-only config screen (`c`) to the command center, showing instance, executor, credential names, pool, pause, loops, scanners, limits and roles. The standing host-mode warning moves out of Needs you and into that screen plus a small `host` header badge.

## Changes
- `internal/snapshot`: new `Config` view (`config.go`) filled from the resolved config and host info; `host-untrusted` is no longer a NeedsItem.
- `internal/servecmd/configinfo.go`: static host facts (credential names only, never values).
- `internal/ui`: `c` key, `config.go` renderer, `host` badge, footers and help text.
- `docs/proposal.md`: keys paragraph documents `c`, the screen and the badge.
- Goldens regenerated.

## Conflicts
- `docs/proposal.md`: kept main's new `n` (run now) wording and re-inserted the config-screen text.
- `internal/ui/view.go`: kept main's detail footer (`↑/↓ job  pgup/pgdn text`) and added `c config`.
- `detail-*.golden` files: took main's version, then regenerated with `go test ./internal/ui -update`.
- `internal/snapshot/config.go`: renamed my `ScannerView` to `ScannerConfig`, because main added a `ScannerView` type in `snapshot.go`. `internal/ui/config_test.go` follows the rename.

## Testing
`go build ./...` and `go test ./internal/...` pass after the merge. I did not run `make lint`.

## Open issues
None.
