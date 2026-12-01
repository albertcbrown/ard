---
role: eng-review
status: done
attempt: 1
verdict: approve
---
The change adds a doc comment above the exported const block in internal/costblock/costblock.go. It starts with the name `Begin` and describes the block, which is what the docs finding asked for. Approved.

## Checks
- Lint: the repository's lint entry point was not run. `gofmt -l internal/costblock` and `go vet ./internal/costblock` both reported nothing.
- Diff coverage: skipped; the change adds only a comment.
