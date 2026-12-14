---
role: engineer
status: done
attempt: 1
---
Adds conditional GETs (ETag / If-None-Match, 304 handling) to the GitHub client's retry transport, request counters, and delta listing (`ListIssuesDelta`, `ListPRsETag`) on `Reader`, with HTTP and fake implementations, so a future mirror can poll cheaply.

## Changes
- `internal/github/transport.go`: bounded ETag store, 304 handling and REST/search/304 counters.
- `internal/github/http.go`: `ListIssuesDelta`, `ListPRsETag`, `RequestStats`. Review fix: `ListPRsETag` now queries `sort=updated&direction=desc`.
- `internal/github/client.go`, `types.go`: new interface methods and types.
- `internal/github/fake/fake.go`, `clienttest/suite.go`: fake implementation and conformance cases.
- Tests (`etag_test.go` etc.) and one line in `docs/proposal.md`.

## Testing
Ran `go test ./...` in `internal/github`; all pass. Review round: `TestListPRsETag` now asserts the sort and direction query, and the new `TestListPRsETagPaginates` covers a two-page list. `gofmt -l` is clean.

## Review findings
- `internal/github/http.go:519`: fixed: the PR list is ordered by update time, newest first, so an update to any open PR changes page 1 and its ETag. Added a multi-page test.

## Open issues
None.
