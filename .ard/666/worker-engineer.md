---
role: engineer
status: done
attempt: 1
---
Adds the shared command-center frame with a five-view switcher (default 3), the Running used/max heading, full-screen help, the `r`/`ctrl+l` redraw key and a single `fit` step that makes every frame exactly width by height. The version is passed from the CLI to the UI for the brand.

## Changes
- `internal/ui/view.go`: `fit`, `Render` (nothing before the first size; too-small message is cut and padded), `frameTop` (repo, view label, health, clock, `today $x/$cap`, limits, `Ard` and version at 80+ columns), key-hint footer, `runningHeading`, `renderHelp`, and `renderBody` (today's screen, shared by all five views).
- `internal/ui/model.go`: `view`, `version`, `sized`; `New` takes `version`; the 80x24 default is gone; resize returns `tea.ClearScreen`.
- `internal/ui/keys.go`: `r`/`ctrl+l` handled before the confirm branches; `1`-`5`, `tab`, `shift+tab`; help ignores other keys and closes on `esc` or `?`.
- `internal/cli`, `internal/servecmd`: `ServeOpts.Version` flows through `serveLoops` and `runWithUI` to `ui.New`.
- `docs/proposal.md`: command-center paragraph updated.
- Tests and goldens: 80x24, 120x40, 200x60 and 18x8, each plain, with help and with the approve confirm, using 500-character CJK/emoji titles, 2 KB event attributes and 60 issues. Also tests for shrink, key handling, the heading table, brand/version at 79 and 80 columns, hostile text, help close and resize.

## Testing
`go vet` on the changed packages and `go test ./...` pass; `gofmt` is clean. `make lint test` timed out in the sandbox, so I ran the commands directly. Goldens were regenerated with `-update` and checked by eye.

## Open issues
- #664 was not readable here, so the names of views 1, 2, 4 and 5 (Stages, Pods, Master-detail, Timeline, Dashboard) are placeholders; only "Master-detail" is given. Edit `viewNames` in `internal/ui/model.go`.
- `fit` keeps SGR styling (the selected-row highlight) and removes control bytes, line breaks and bidi marks rather than calling `Clean`, which would strip styling. Untrusted text is still cleaned at its source.
- Help lists only keys that exist today, with no glossary, as the plan says.
