# Plan for #970

## Implementation

### Steps
All changes are in `internal/github` (plus one docs line). Reader implementers are only `HTTP` (`internal/github/http.go`) and `Fake` (`internal/github/fake/fake.go`); `cachingReader` in `internal/servecmd/snapshot.go` embeds `github.Reader`, so it compiles unchanged and new methods pass through. Confirm with `go build ./...` after step 3.

1. `internal/github/types.go` (new types):
   - `type IssuesDelta struct { Issues []Issue; ETag string; NotModified bool }` (Issues include PRs; `Issue` already marks PRs, check `issueFrom` in convert.go and expose an `IsPR` field only if one is missing).
   - `type PRList struct { PRs []PullRequest; ETag string; NotModified bool }`.
   - `type RequestStats struct { REST, Search, NotModified int64 }`.
2. `internal/github/transport.go`: ETag store in `retryTransport` (new `etags *etagStore`, a mutex-guarded LRU keyed by method-less GET URL string with query, capped at 256 entries, bodies over 1 MiB not stored, `/search/` never stored).
   - On a GET with no caller-supplied `If-None-Match`, add `If-None-Match` from the store. On 200 with an `ETag` header, store etag, body, and `Link`/`Content-Type` headers. On 304 where the store injected the header, return a synthesized 200 with the cached body and headers plus the marker header `X-Ard-Not-Modified: true`, so existing callers see identical data (no behaviour change).
   - When the caller set `If-None-Match` itself (delta listing), pass the 304 through untouched and count it.
   - Counters (`atomic.Int64`): after each final response, `/search/` counts as search, else REST; 304 also increments NotModified. Method `(t *retryTransport) stats() RequestStats`. Retries each count as a request (they hit GitHub).
   - Keep the read-only and redirect rules as they are.
3. `internal/github/http.go`:
   - Keep a pointer to the retry transport in `HTTP` (set in `wrap`) and add `func (h *HTTP) RequestStats() RequestStats` (not on `Reader`).
   - `ListIssuesDelta(ctx, since time.Time, etag string) (IssuesDelta, error)`: `GET /repos/{o}/{r}/issues?state=all&sort=updated&direction=desc&since=<RFC3339>&per_page=100`, all pages, PRs included. Send `If-None-Match: etag` on page 1 only when etag is non-empty; a 304 on page 1 returns `NotModified: true`, the same etag, no items, nil error. `ETag` is page 1's header. Build the request with `h.gh.NewRequest`/`Do` (or `IssueListByRepoOptions{State:"all",Sort:"updated",Direction:"desc",Since:since}`) and check how go-github v88 surfaces 304 (it may return a `*gogh.NotModifiedError`-style error or a plain `ErrorResponse`; handle that case explicitly and never via `h.fail`).
   - `ListPRsETag(ctx, etag string) (PRList, error)`: open PRs, `GET /pulls?state=open&per_page=100`, same 304 handling. Keep `ListPRs` unchanged.
   - Add both to `Reader` in `internal/github/client.go` with doc comments.
4. `internal/github/fake/fake.go`: implement both. Delta returns items with `UpdatedAt >= since`, newest first, PRs included, paged at the fake's page size if it has one. ETag is a stable hash of (ids, updated_at) of the result set; if the caller's etag equals it, return `NotModified`. Honour the fake's `beginRead` and failure injection like `ListIssues` (line 514).
5. `internal/github/clienttest/suite.go`: add conformance cases (see Test plan). Run for both fake and HTTP via the existing callers; the integration-tag run stays out of `make test`.
6. `docs/proposal.md`: one sentence in the GitHub client section (near the "GitHub client never follows redirects" paragraph): the transport sends `If-None-Match` on repeated GETs and treats 304 as unchanged, and counts REST, search and 304 requests. Do not claim 304s are free of rate-limit points unless the worker confirms it from GitHub's docs.

### Network inputs
None.

### Test plan
Command: `make lint test` (no network; use `httptest` servers and the fake).
- `internal/github/transport_test.go`:
  - `TestETagSecondGetSendsIfNoneMatch`: first GET 200 with ETag, second GET carries `If-None-Match`; server answers 304; caller sees 200, the original body, and the marker header.
  - `TestETagKeyedByQuery`: different query on the same path gets no header.
  - `TestETagNotStoredForSearchOrOversize`.
  - `TestETagCallerHeaderPassesThrough304`.
  - `TestETagEvictsAtCap`.
  - `TestRequestStatsCounts`: two REST, one search, one 304 give `{REST:3, Search:1, NotModified:1}` per the counting rule; retries counted.
  - Race: run concurrent GETs under `-race`.
- `internal/github/http_test.go`: `TestListIssuesDeltaParams` (query has state=all, sort, direction, since), `...Paginates` (3 pages, PRs kept), `...NotModified` (etag sent only on page 1; 304 gives NotModified, nil error), `...Error` (500 gives wrapped error), `TestListPRsETag` likewise, `TestRequestStatsExposed`.
- `internal/github/fake/fake_test.go` and `clienttest/suite.go`: `DeltaSince` (older items excluded), `DeltaIncludesPRs`, `DeltaNotModifiedWithEtag`, `DeltaEtagChangesAfterUpdate`, `PRsETag304`.
- Existing tests unchanged and passing proves no behaviour change for current callers.

### Risk
Low to medium. `Reader` gains two methods (public interface; only HTTP and Fake implement it, wrappers embed it). The transport change touches every GET, so a stale-cache bug would affect all callers; the 304 path returns exactly what GitHub last sent and the store is bounded. Concurrency: the store and counters need a mutex or atomics. No protected paths (`.github/` untouched), no migrations, no security-sensitive code, though cached bodies stay in memory only.

### Size
M (about 300 to 500 changed lines with tests; mostly tests). Files: `internal/github/types.go`, `transport.go`, `http.go`, `client.go`, `fake/fake.go`, `clienttest/suite.go`, `transport_test.go`, `http_test.go`, `fake/fake_test.go`, `docs/proposal.md`.
