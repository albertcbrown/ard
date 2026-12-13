---
role: engineer
status: done
attempt: 1
---
Adds page-specific help for the scanner detail page and a footer that ends in `? all keys`, so `?` lists exactly the keys that work there.

## Changes
- `internal/ui/help.go`: `scannerHelp()` (Move, Look, Other), `flattenHelp`, and `helpLinesFor(m)`, which picks the scanner help on that page. `helpFor` is unchanged.
- `internal/ui/view.go`: `renderHelp` uses `helpLinesFor`; the scanner footer says `? all keys` (both under 80 cells).
- `internal/ui/scannerhelp_test.go`: group, key-consistency (both directions, run list and log), footer width, golden and help-return tests.
- `internal/ui/testdata/scanner-help-*.golden`: new goldens.
- `docs/proposal.md`: the scanner-page key description and the page-specific help sentence.

## Testing
`go test ./internal/ui` passes; goldens generated with `-update` and reviewed. gofmt and vet are clean. I did not run `make lint`.

## Open issues
- The proposal said `n` runs the scanner from the scanner page, but the handler ignores `n` there. The docs and help now say it does nothing; nothing was rebound. A maintainer should decide whether `n` should work there.
- No key changes an issue, filters or runs anything on this page, so those groups are left out.
- The existing scanner page goldens did not include the footer, so they are unchanged.
- Sibling help issues edit the same files; expect merge conflicts.
