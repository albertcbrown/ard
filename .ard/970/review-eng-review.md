---
role: eng-review
status: done
attempt: 1
verdict: changes
findings:
  - file: "internal/github/http.go"
    line: 519
    severity: medium
    blocking: true
    message: |
      ListPRsETag only sends and trusts the ETag of page 1, but the query uses GitHub's default order (created), so a change to an open PR that sits on page 2 or later does not alter page 1's ETag.
      A 304 then reports "unchanged" while PR labels, head or state changed, leaving the future mirror stale for repos with more than 100 open PRs.
      Query with `sort=updated&direction=desc` (as ListIssuesDelta does) so any update moves the PR onto page 1, and add a test with more than one page.
---
The change builds, tests pass and it follows plan.md. ListPRsETag keys its ETag on page 1 of a created-ordered list, so updates to later pages go unseen. Changes are needed for that.

## Checks
- Lint: `make lint` output was truncated by dependency downloads; it showed only a parse error in `internal/roles/testdata/docs/skips/src/_x.go`, a pre-existing testdata file the change did not touch. `go build ./...` and `go vet ./internal/...` are clean.
- Diff coverage: `go test -cover ./internal/github/...` passes (github 89.4%, fake 78.6%). Tests cover If-None-Match, 304, eviction, counters, ListIssuesDelta and ListPRsETag. I did not check line-level coverage.
