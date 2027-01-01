---
role: engineer
status: done
attempt: 1
---
Makes the issue page Description a focus stop (Jobs, Related, Description) that scrolls by line, page and to either end, shows its position in the title, and opens in a full-page reader. Long issue bodies were cut off before and could only be paged five lines at a time.

## Changes
- `internal/keymap/keymap.go`: reworded panel and move actions; new `issue_detail` actions `scroll_top`, `scroll_bottom`, `full_screen`.
- `internal/ui/` (`detail.go`, `keys.go`, `model.go`, `related.go`, `view.go`, `help.go`): `focusDesc` stop with wrap and skipping of absent panels, scroll keys, focused styling and sizing, `Description · a–b of N` title with `↓ more`, cut-body line, hints and `?` help.
- `internal/ui/descpage.go` (new): full-page reader that ignores all keys except scroll, `o`, `?`, quit and back.
- Tests and goldens in `internal/ui` and `internal/keymap`.
- Docs: `docs/site/keys.md`, `docs/site/command-center/issue-and-job-pages.md`, `docs/proposal.md`.

## Testing
The previous run failed only in `TestRealDocsCommandsExist` (`internal/docscheck`): `cli.md:3` and `cli.md:15` mention `ard --help` and `ard help`, which the checker does not recognise. This failure is not caused by the change. `docs/site/cli.md` was last edited in an earlier commit on main (275d61c) and this change does not touch it or the checker. I reproduced it with `go test ./internal/docscheck` and made no further edits. All other packages, including `internal/ui` and `internal/keymap`, pass.

## Open issues
- `make test` stays red until the `cli.md` / `docscheck` mismatch is fixed on main, separately from this change.
- Resize while the reader is open is handled by clamping but has no dedicated test.
- The focus fallback runs at key and render time, not in the snapshot handler.
