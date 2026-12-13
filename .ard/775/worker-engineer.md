---
role: engineer
status: done
attempt: 1
---
Adds a job-page help screen listing exactly the keys the job page accepts, with a matching footer, and resolves the merge of main (which added the scanner page help) into the branch.

## Changes
- internal/ui/help.go: `jobPageHelp` (Move, Look, Other groups) kept alongside main's `scannerHelp`, `helpLines` and `helpLinesFor`.
- docs/proposal.md: job-page paragraph from this branch, scanner-page paragraph from main.
- Job page view, footer and tests/goldens as before.

## Testing
Ran `go build ./...` and `go test ./internal/ui` after the merge; both pass.

## Conflicts
- docs/proposal.md: kept this branch's job-page bullet and main's scanner-page bullet.
- internal/ui/help.go: kept both sides' functions (`jobPageHelp` plus main's `helpLines`/`helpLinesFor`).

## Open issues
- The issue's Change the issue, Filter and Run groups are left out of the job-page help, because no such key works on that page.
