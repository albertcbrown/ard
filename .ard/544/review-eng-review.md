---
role: eng-review
status: done
attempt: 1
verdict: approve
---
The change is comment-only. It documents the DefaultMaxBytes const block and moves the stray gitleaksWaitDelay const out of the Gitleaks doc comment, so Gitleaks now has a proper doc comment. Both findings in the issue are addressed. Approved.

## Checks
- Lint: no repository lint entry point was run. As a fallback I ran `gofmt -l internal/redact` and `go vet ./internal/redact`, and both were clean.
- Diff coverage: skipped; the change adds no code lines.
