---
role: engineer
status: done
attempt: 1
---
Adds conditional GETs to the GitHub client's retry transport (ETag store, If-None-Match, 304 handled), a delta issue listing and an ETag-aware open-PR listing on the Reader interface, and request counters by type. Existing callers see identical data.

## Changes
- `internal/github/transport.go`: bounded (256 entries, 1 MiB per body) LRU ETag store keyed by URL and Accept; repeated GETs send `If-None-Match` and a 304 comes back as the cached 200 with an `X-Ard-Not-Modified` marker. A caller-set `If-None-Match` passes the 304 through. Search requests are never cached. Atomic counters for REST, search and 304 (each attempt counts, retries included; a 304 counts in REST/Search and NotModified).
- `internal/github/http.go`, `client.go`, `types.go`: `ListIssuesDelta` and `ListPRsETag` on `Reader` (etag sent on page 1 only, 304 gives `NotModified`), types `IssuesDelta`, `PRList`, `RequestStats`, and `(*HTTP).RequestStats()`.
- `internal/github/fake/fake.go`: both methods, with content-derived ETags.
- `internal/github/clienttest/suite.go`: conformance cases `IssuesDelta`, `IssuesDeltaIncludesPRs`, `PRsETag`.
- `internal/github/etag_test.go`: transport, counter, concurrency and HTTP-client tests.
- `docs/proposal.md`: one bullet on conditional requests.

## Testing
`make lint test` passes; `go test -race ./internal/github/...` passes. No network in tests. The caching reader in servecmd and the prwatch/servecmd test wrappers compile unchanged.

## Open issues
- Whether a 304 costs primary or secondary rate-limit points was not verified; the docs sentence says so.
- The new conformance cases skip the exact-ETag assertions under eventual consistency (real GitHub); they are not run against GitHub here.
