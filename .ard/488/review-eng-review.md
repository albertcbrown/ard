---
role: eng-review
status: done
attempt: 1
verdict: approve
---
The change adds accurate doc comments to GuardError.Error and GuardError.Unwrap, which is what issue #488 asks for. No code is altered. Approved.

## Checks
- Lint: no repository lint entry point was run. `gofmt -l internal/committer` reports nothing.
- Diff coverage: skipped; the change adds comments only.
