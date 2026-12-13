---
role: engineer
status: done
attempt: 1
---
Adds page-specific help and a matching footer to the job detail page, so `?` lists exactly the keys `jobKey` handles. A table test keeps the help and the handler in step.

## Changes
- `internal/ui/help.go`: `viewJobPage` (-1) and `jobPageHelp()` with Move, Look and Other groups; `helpFor` returns it. The Change the issue, Filter and Run groups are left out because no key on this page does those things.
- `internal/ui/view.go`: help for the job page skips the "Blocking reasons" glossary, as the config page does. The footer now ends `? all keys  q quit` (list: `esc back  ↑/↓ file  enter view`; file view: `esc back  pgup/pgdn scroll`), under 80 cells.
- `internal/ui/help_test.go`: tests for the groups, key consistency, footer width and the help goldens.
- Goldens: five job goldens updated for the footer; new `job-help-80x24` and `job-help-120x40`.
- `docs/proposal.md`: job page key list, footer and `?` help.

## Testing
`go test ./internal/ui` passes and `go vet ./internal/ui` is clean. `TestJobPageKeyConsistency` checks every listed key has an effect in the state where it works, and that every other letter, digit, symbol, tab and arrow key does nothing on the page. `make lint` stops at `go vet ./...` on `internal/roles/testdata/docs/skips/src/_x.go` (a parse error in a file I did not touch); I did not run the full `make test`.

## Open issues
- `enter` and `j/k` differ from view 2 (they view a file and pick a file); the help rows say so. No real key clash, so nothing was rebound.
- `ctrl+u`/`ctrl+d` scroll the file view but were undocumented before; they are now listed.
- Sibling help issues touch the same files and may conflict.
