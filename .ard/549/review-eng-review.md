---
role: eng-review
status: done
attempt: 1
verdict: approve
---
The change adds a doc comment above the const block starting with `Name`, which is what the docs finding asks for. It is comment-only and starts with the name, as the Go doc convention requires. Approved.

## Checks
- Lint: no repository lint entry point was run. I ran `gofmt -l internal/scanner/stale`, which reported nothing.
- Build: `go build ./internal/scanner/stale` only downloaded modules in the output I saw, and I did not confirm it compiled. The change adds only comment lines, so a compile error is not plausible.
- Diff coverage: skipped; the change adds no code lines.
