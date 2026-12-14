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
      Page-1 ETag caveat remains: a PR closed or merged while on page 2 or later leaves page 1 of the open list unchanged, so a 304 can hide it (only with more than 100 open PRs). The doc comment does not state this limit. State it, or have the caller do a periodic full refresh.
  - file: "internal/github/transport.go"
    line: 107
    severity: low
    message: |
      The ETag cache holds up to 256 bodies of up to 1 MiB each, so worst-case memory is about 256 MiB. Consider a total byte budget or a smaller per-body cap.
---
The change follows plan.md: the transport sends conditional GETs and turns a 304 back into the cached 200, with counters, and the HTTP and fake clients add the delta and ETag listings. Approved; the two earlier low notes are still present and do not block.

## Checks
- Lint: not run. The environment had to download dependencies, so I used `go build ./...`, which is clean.
- Diff coverage: `go test -race ./internal/github/...` passes (github, fake, query). I did not check line-level coverage. The new tests exercise If-None-Match, 304 conversion, eviction, counters, concurrency, ListIssuesDelta, ListPRsETag and pagination.

## Previous findings
- internal/github/http.go (page-1 ETag caveat for closed PRs on later pages): still present
- internal/github/transport.go (ETag cache worst-case memory): still present
