---
role: eng-review
status: done
attempt: 1
verdict: approve
---
The change adds doc comments above the two exported const blocks the issue names. It touches no code, and the comments are accurate. Approved.

## Checks
- Lint: no repository lint entry point was run. As a fallback, `gofmt -l internal/config` reported nothing and `go build ./internal/config` succeeded.
- Diff coverage: skipped; the change adds only comments.
