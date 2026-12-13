---
role: engineer
status: done
attempt: 1
---
View 5 (Calm) has its own `?` help listing exactly the keys that work there, and a footer of at most 5 keys plus `? all keys`. This round merges main, which added a scanner-page help, into the branch.

## Changes
- `internal/ui/help.go`: `calmHelp` for view 5; `helpFor(5)` returns it. Footer logic for Calm in `internal/ui/view.go`.
- `internal/ui/help_test.go`, new Calm tests and `testdata/` goldens at 80x24 and 120x40.
- `docs/proposal.md`: describes the view 5 help and footer.

## Conflicts
- `internal/ui/help.go`: kept both `calmHelp` and main's `scannerHelp`, and main's `flattenHelp`, `helpLines` and `helpLinesFor`.
- `docs/proposal.md`: merged the help sentence. It says views 1 to 5 plus the scanner page, and keeps the view 5 and scanner text.

## Testing
`gofmt -l internal/ui` is clean, `go vet ./internal/ui` is clean and `go test ./internal/ui` passes after the merge. I did not run the other packages. No conflict markers remain.

## Open issues
None.
