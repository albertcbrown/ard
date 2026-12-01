---
role: eng-review
status: done
attempt: 1
verdict: approve
---
The change adds doc comments to the three undocumented DryRun methods the issue lists. The comments match the code (title and body are redacted, and only set fields are recorded). Approved.

## Checks
- Lint: no repository lint entry point was run; `gofmt -l internal/effects` reports nothing.
- Diff coverage: skipped; the change adds only comments.
