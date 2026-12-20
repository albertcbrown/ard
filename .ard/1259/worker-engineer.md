---
role: engineer
status: done
attempt: 1
---
Adds a remappable dashboard action `full_log` (default `l`) that opens `serve.log` in the shared log viewport, so the Recent events hint now has a key behind it. The hint is built from the effective key and dropped when there is no log path.

## Changes
- `internal/keymap/keymap.go`: new dashboard action `full_log`.
- `internal/ui/ctllog.go` (new): controller log page (reads the last 1 MiB, follows the end, refreshes on tick, reuses scroll, wrap, full-screen and filter keys; esc returns) and the hint helpers.
- `internal/ui/{model,keys,view,dashboard,help,jobpage,logfilter}.go`: wiring, hint from `keyLabel`, help line, full-screen and filter support.
- Tests: `ctllog_test.go` (open/back/filter/full, no path, remap at three widths, read error, empty, tail of a large file), keymap test, and a new no-key-literals check that fails on a key-literal `dashBox` title. Two remap tests now also move `full_log`, because they map the global `open` to `l`.
- Docs: `keys.md`, `command-center.md`, `proposal.md`; help goldens regenerated (one new help line).

## Testing
`go test` for `internal/ui`, `internal/keymap`, `internal/docscheck`, `internal/config`, `internal/cli`, `cmd/ard` pass. `make lint` stops on `internal/roles/testdata/docs/skips/src/_x.go` (go vet parse error in an unrelated fixture, not touched by this change). The full `go test ./...` exceeded the tool time limit here, so it was not run in full.

## Open issues
- Action unbinding is not possible in the key map (empty list is an error), so the "unbound" hint case is handled in code but not testable.
- A user who maps `l` on the dashboard to another action now gets a config conflict.
- The 1 MiB tail cap is my choice, as the plan noted.
