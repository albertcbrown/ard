---
role: engineer
status: done
attempt: 1
---
Adds page-specific help and a shorter footer for the command center's master-detail view (view 3), so `?` lists only the keys that work there and the footer ends in `? all keys` within 80 cells.

## Changes
- `internal/ui/help.go`: `helpFor(3)` returns new `masterDetailHelp()` with groups Move, Look, Change the issue, Other. Rows mark keys that need a selected issue, list the Log tab keys, and say that left/right, esc, n, R and w do nothing here. No Filter or Run group (no such keys on view 3; a comment marks where #780 adds Filter).
- `internal/ui/masterdetail.go`, `view.go`: new `mdFooter()` (`j/k move  enter detail  [ ] tabs  o open  a approve  h human  H hold  ? all keys`, plus `v raw` on the Log tab), dropping `H hold`, `h human`, `a approve` in turn to fit 80 cells.
- `internal/ui/help_test.go`: `TestHelpForViewThree`, `TestMasterDetailKeyConsistency` (every listed key has an effect; every key with an effect on any tab, selection or log state is listed; selection-needing keys are inert with no selection), `TestMDFooterWidths`, `TestMDHelpGolden`; `TestHelpOtherViewsUnchanged` now covers views 4 and 5.
- `controls_test.go`, `ui_test.go`: three tests that read the shared help or old view 3 footer now use view 4.
- `internal/ui/testdata`: regenerated view 3 goldens (footer row only, plus the 80x24 and larger help frames) and new `md-help-*.golden`.
- `docs/proposal.md`: key description updated for view 3 help and footer.

## Testing
`go test ./internal/ui/...` passes. Goldens regenerated with `-update`; no network used. The whole-repo `go test ./...` timed out here after 2 minutes, so only the ui package was run.

## Open issues
- Real difference from view 2: left/right and esc do nothing on view 3 (tabs use `[` `]`), and up/down scroll the log on the Log tab while j/k still move the issue. The help says so; nothing was rebound.
- ctrl+u/ctrl+d scroll the Log tab and were unlisted; they are now listed.
- Sibling help issues (772 to 777) edit the same help, footer and docs paragraph; expect merge conflicts.
