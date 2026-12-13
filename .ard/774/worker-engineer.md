---
role: engineer
status: done
attempt: 1
---
Adds page-specific help and a shorter footer for the command center's issue detail page. `?` there now lists only the keys the page handles, so nothing is listed that does nothing.

## Changes
- `internal/ui/help.go`: new `viewDetail` and `detailHelp()` (Move, Look, Change the issue, Other), wired into `helpFor` and `helpLinesFor`. It says j/k mean blocked issues here and that `a` does not exist on this page.
- `internal/ui/view.go`: the detail footer is now 4-5 keys plus `? all keys`. With controls on, `h human  H hold` replace `j/k blocked`. Confirm and quit footers are unchanged.
- `internal/ui/help_test.go`: `TestDetailHelpGroups`, `TestDetailKeyConsistency` (table against `handleKey` over a wide key set, with the listed set derived from the help text), `TestDetailFooterWidths` and `TestDetailHelpGolden`.
- `internal/ui/testdata`: regenerated the detail goldens (footer line only) and added `detail-help-80x24.golden` and `detail-help-120x40.golden`.
- `docs/proposal.md`: one clause in the key description for the issue detail page's help and footer.

## Testing
`go vet ./internal/ui`, `gofmt -l` and `go test ./internal/ui` all pass. I did not run the full `make lint test`. No network was used.

## Open issues
- There are no Filter or Run groups, because no key on this page filters or runs anything. A maintainer should confirm.
- The `j/k` meaning clashes with view 2 (cards there, blocked issues here). It is stated in the help row, not rebound.
- `docs/proposal.md` may conflict with #791.
