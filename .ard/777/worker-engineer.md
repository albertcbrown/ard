---
role: engineer
status: done
attempt: 1
---
Adds page-specific help to the config screen (c): `?` now opens a help page listing only the keys that work there, and the screen's bottom border carries a short footer ending in `? all keys`.

## Changes
- internal/ui/help.go: `configHelp` sections (Move, Other) plus `viewConfig`; `helpFor(viewConfig)` returns them.
- internal/ui/keys.go: on the config screen `?` opens help; while it is open only `?`/`esc` close it (back to config, scroll kept).
- internal/ui/view.go: help is drawn over the config screen, without the blocking-reasons glossary.
- internal/ui/config.go: `configFooter` in the bottom border (fits 80 cells; dropped when too narrow).
- internal/ui/config_test.go: updated open/close test; table test of handled vs inert keys against the help; help open/return test; footer and help golden tests.
- testdata: four config goldens regenerated, `config-help-80x24.golden` added.
- docs/proposal.md: config screen key description updated.

## Testing
Fix round. The previous `make lint test` run failed only in `internal/setupcmd` (`TestOpenBrowser/runs_opener`, a 5s timeout waiting for a browser opener). That package is not touched by this change. It passes when rerun alone, so it was flaky under full-suite load. `go test ./internal/ui/` passes. The `go vet` line about `internal/roles/testdata/docs/skips/src/_x.go` is a deliberately malformed fixture and not related to this change. No code changes were needed this round.

## Open issues
- Look, Change the issue, Filter and Run groups are omitted: no key on this page belongs to them.
- Differs from other views: `q` does nothing here, and `esc`/`c` close the page; the help says so.
- `?` was inert on this page before; it now opens help.
- Issues 770-776 touch the same files; expect merge conflicts.
