---
role: eng-review
status: done
attempt: 1
verdict: approve
findings:
  - file: "internal/snapshot/blocking.go"
    line: 127
    severity: low
    blocking: false
    message: |
      The TimelineEntry comment says "newest first in IssueDetail", but Timeline() returns entries oldest first, and the new UI code relies on that.
      The line is not part of this change. Fix the comment so the next reader does not flip the order again.
---
The change gives open and closed issues one layout, with jobs oldest first, the running job (else the newest) selected on open, a live duration for a running job, and `openJob` mapping the row to the job ID. It follows the issue and covers every golden case at 80 and 120 columns. I found no blocking problems.

## Checks
- Lint: the Makefile was not consulted. I ran `go vet ./internal/ui/` and `gofmt -l internal/ui`, which report nothing.
- Tests: `go test ./internal/ui/` passes. It covers order, selection on open, row restore after `esc`, live duration, the row-to-job-ID mapping, description structure, closed state reasons and edge cases. It also runs the 16 new goldens (8 cases at 80x24 and 120x40).
- Diff coverage: not measured. I judged it by reading the tests against the added functions. `detailTotals`, `closedText`, `descAll`, `listIndent` and `defaultJobSel` are all exercised through the goldens and unit tests.
- Proposal: the issue-detail bullet in `docs/proposal.md` is updated, as the issue asks.
