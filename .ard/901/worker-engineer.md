---
role: engineer
status: done
attempt: 1
---
Gives open and closed issues one detail page layout (Facts, Jobs, Description), with jobs listed oldest first, attempt and live duration for a running job, the running (else newest) job selected on open, and a description that keeps line breaks, headings and lists. Issues beyond the closed-issue cache show jobs, totals and a note.

## Changes
- `internal/ui/detail.go`: closed-issue stub removed. New Facts panel (link, reporter, PR, labels, totals). `detailJobList` feeds table, selection and `openJob` from one oldest-first list (loaded `IssueJobs`, else the snapshot timeline). `detailJob == -1` means "not chosen"; `jobSel`/`defaultJobSel` resolve it. `jobRows` has new columns and a live running duration. `descAll` keeps structure with hanging indent for list items. Closed state text and beyond-window note.
- `internal/ui/jobpage.go`: `openJob` indexes the same list directly (the `len-1-` flip is gone) and works for closed issues.
- `internal/ui/model.go`: comment on `detailJob`.
- Tests: new `detail_layout_test.go` (8 golden cases at 80x24 and 120x40, order, selection, row mapping, esc row restore, live duration, body structure, state reasons, edge cases). Updated detail, job page and existing goldens.
- `docs/proposal.md`: new issue-detail bullet before the job-page bullet.

## Testing
`go test ./...` passes. Goldens regenerated with `-update` and reviewed. `make lint` stops at `go vet` on `internal/roles/testdata/docs/skips/src/_x.go` (a fixture, not touched here).

## Open issues
- At 80x24 an open issue with a long Why/Do section cuts the Facts or Description panel; the closed layout shows everything.
- The plan said the snapshot timeline is newest first; it is oldest first, so it is used as is.
- The old `Links` and `Labels` panels are merged into Facts; `o` still opens the issue (key handling untouched, left to #903).
