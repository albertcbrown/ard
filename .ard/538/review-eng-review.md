---
role: eng-review
status: done
attempt: 1
verdict: approve
---
The change adds a doc comment above the Type const block, which is what the issue asks for. The comment is accurate and starts with the first name in the block. Approved.

## Checks
- Lint: no repository lint entry point was run; I used `gofmt -l internal/github/query`, which reported nothing, and `go build ./internal/github/query`, which succeeded.
- Diff coverage: skipped; the change adds only a comment.
