---
role: eng-review
status: done
attempt: 1
verdict: approve
findings:
  - file: "internal/github/http.go"
    line: 518
    severity: low
    message: |
      Page-1 ETag caveat: ListPRsETag lists open PRs sorted by update time, so an update moves a PR to page 1. But a PR that is closed or merged while on page 2 or later leaves the open list without changing page 1, so a 304 can hide that (only with more than 100 open PRs). The part 6 caller should do a periodic full refresh, or the doc comment should state this limit.
  - file: "internal/github/transport.go"
    line: 717
    severity: low
    message: |
      The ETag cache holds up to 256 bodies of up to 1 MiB each, so worst-case memory is about 256 MiB. Consider a total byte budget, or a smaller per-body cap.
---
The previous finding is fixed: ListPRsETag now sorts by update time, and a pagination test was added. The change follows plan.md, and the tests pass with the race detector. Approved, with two non-blocking notes.

## Checks
- Lint: not re-run. The previous round's `make lint` was truncated by dependency downloads. `go build ./...` and `go vet ./internal/github/...` are clean.
- Diff coverage: `go test -race -cover ./internal/github/...` passes (github 89.4%, fake 78.6%). I did not check line-level coverage. New tests exercise If-None-Match, 304 conversion, eviction, counters, ListIssuesDelta, ListPRsETag and pagination.

## Previous findings
- internal/github/http.go (ListPRsETag ordered by created): resolved
