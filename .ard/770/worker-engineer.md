---
role: engineer
status: done
attempt: 1
---
Adds page-specific help for view 1 (Dashboard): `?` lists exactly the keys that work there, grouped Move, Look, Change the issue, Run, Other. The footer now shows the top keys and `? all keys`.

## Changes
- `internal/ui/help.go`: `helpFor` is a switch; new `dashHelp()` for view 1, view 2 moved to `stagesHelp()` unchanged.
- `internal/ui/dashfocus.go`, `view.go`: new `dashFooter()` (left/right box, j/k move, enter, n run now, h human, a approve; at most 5 keys, then `? all keys`, under 80 cells).
- `internal/ui/help_test.go`: `TestHelpForViewOneGroups`, `TestDashKeyConsistency` (listed keys all work; every single-character key with an effect in any box or selection is listed, except aliases `=` and `_`), `TestDashFooterWidths`, `TestDashHelpGolden`; the unchanged-views test now covers 3-5.
- Goldens: dashboard footers regenerated; new `dashboard-help-80x24` and `120x40`.
- `docs/proposal.md`: key description for view 1 help and footer.

## Testing
`go test ./internal/ui/...` passes after `-update` for the goldens; `go vet` and `gofmt -l` are clean on the package. The ui_test golden (view 3) did not change.

## Open issues
- Differences from view 2, nothing rebound: left/right move boxes, not stages; `n` works only in the Next tick box; `R` and `w` do nothing here and are not listed (help says so); enter on a scanner row opens the scanner page.
- The Filter group is omitted because no filter key exists on view 1 yet (#744, #780 add it; a comment marks the spot).
- The footer shows `h human` and `a approve` but not `H hold`, to stay within five keys; help lists it.
- `make fmt` fails on an unrelated testdata file (`internal/roles/testdata/docs/skips/src/_x.go`), and the full `make lint test` timed out here, so only the ui package was run.
- Other help issues edit `helpFor`; merge conflicts are possible.
