---
role: engineer
status: done
attempt: 1
---
Adds a read-only config screen to the command center (key `c`, from every view) and a non-blinking `host` header badge, and removes the standing host-executor warning from Needs you / Do next. The warning now lives in a plain `snapshot.Config` view that the screen and badge read.

## Changes
- `internal/snapshot`: new `Config` view (`config.go`), `Snapshot.Config`, `Sources.Info`; `open.go` no longer adds the `host-untrusted` NeedsItem and sets `Config.HostUntrusted` (executor mode host, or the sticky host event when the mode is unknown).
- `internal/servecmd`: `configinfo.go` builds the static part (repo, version, vcs revision, shortened paths, dry-run, image name and digest, auth mode and credential variable NAME only, host reach text); wiring carries version, config path, pause path and dry-run.
- `internal/ui`: `config.go` renders the screen (sections: Instance, Executor, Model credentials, Pool and pause, Loops and scanners, Limits, Roles); `c`/`esc` close it, `j`/`k` scroll, other keys are inert; header badge, footers and help text updated. All strings go through `Clean`/`Trunc`.
- `docs/proposal.md`: command-center paragraph documents `c`, the screen, the badge and the removal from Needs you.
- Tests and goldens: new config goldens (host and Docker, 80x24 and 160x45); other goldens regenerated for the footer change and the removed host item.

## Testing
`make lint test`: all packages pass (go vet prints a pre-existing parse note for a deliberately broken testdata file). Added: `TestHostModeNotInNeedsYou`, `TestConfigViewFromResolved`, the sticky-flag check (snapshot); `TestConfigInfoHasNoSecret` (servecmd, planted token); config golden, content, open/close from views 1-5 and the detail, scroll, badge-only-in-host-mode, not-loaded, too-small and no-secret-in-frame tests (ui). Tests that planted a `host-untrusted` item now use `failed`.

## Open issues
- The footers dropped no hint but are longer; at 80 columns they are cut with an ellipsis (as before). The view-3 footer needs about 110 columns to show every hint; one existing test now checks hints at width 120.
- At 80x24 the host-mode screen does not fit; `j`/`k` scroll it, with a position row at the bottom.
- The host flag uses the executor mode from `Info` first and falls back to the sticky host event only when the mode is unknown.
