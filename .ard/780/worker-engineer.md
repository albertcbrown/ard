---
role: engineer
status: done
attempt: 1
---
Adds command-center view 6 (Issue list): a table of open and recently closed issues with search, filters, sort and Enter to the issue detail. View 2 is renamed Agents, and issue search now lives on view 6 (`/` on Agents jumps there), following the owner's decisions in the comments.

## Changes
- GitHub and cache: `Issue.Assignees` (logins); `CachedIssue` gains `Assignees`, `AllLabels` and `UpdatedAt`, filled by the issues loop. The 7-day closed window and 200-issue cap are unchanged.
- Snapshot: new `IssueList` of `ListedIssue` rows (status word via `issueStatus`/`closedStatus`, total cost from the existing cost cache, raw text).
- UI (`internal/ui/issuelist.go`): columns `#`, Title, Labels, Assignee, Status, Cost with width bands (Assignee drops below 100 columns, Labels below 90); `/` search (title or cleaned body, plain text, case-insensitive); `f`/`F` open/closed/all; `l` filter bar for statuses and one label; `s`/`S` sort with a header arrow; `R` on views 2 and 6; `esc` returns to the same row by issue number.
- Keys, header, footer and help: `6`, tab and shift+tab cycle six views; `helpFor(6)`; view 2 named Agents in the header, help and comments.
- Docs: `docs/proposal.md` describes Agents, view 6 and the `1`-`6` keys.
- Tests: new UI tests (filters, search, sort, columns per width, enter/esc, keys, reload, clean, edges), four new goldens at 80x24, 120x40, 160x45, 200x60, snapshot and assignee conversion tests; existing tests and help/view goldens updated for six views.

## Testing
`go test ./internal/...` passes, including the docs drift test. `go vet` and `gofmt` on the changed files are clean.

## Open issues
- `make lint` stops on `gofmt -l .` because `internal/roles/testdata/docs/skips/src/_x.go` is an intentionally unparsable fixture; it is untouched by this change.
- The filter bar key is `l` (unused elsewhere). The bar sets statuses and one label; the title-keyword filter from the issue text is not added separately, since `/` covers title and body and the owner's comment limits the bar to status and label.
- Enter on a closed issue opens the detail page, which says the issue is no longer open (the detail reads the open-issue snapshot). `h`/`H`/`t`/`a` on a closed row toast instead of prompting.
- The #744 branch was not available, so the search and filter helpers are new. The header shows the issue cache's as-of time as the refresh age (no separate #746 helper exists on main).
