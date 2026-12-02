---
role: eng-review
status: done
attempt: 1
verdict: approve
---
The change only rewrites the doc comment on Fake.ListPods. It starts with the method name and matches the code: an empty selector matches every pod in ns, and a bad selector returns an error. Approved.

## Checks
- Lint: the repository lint entry point was not run for this comment-only change. `gofmt -l` on the package reports nothing.
- Diff coverage: skipped; the change adds no code lines.
