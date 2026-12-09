---
role: eng-review
status: done
attempt: 1
verdict: approve
---
The change adds an accurate doc comment above Reject.String in internal/worker/guard.go and changes no behaviour. It matches the issue. Approved.

## Checks
- Lint: not run. The change is a comment only. `gofmt -l internal/worker` reports nothing.
- Diff coverage: skipped; the change adds no code lines.
- The comment matches the code. It names the three output forms (path:line: why, path: why, reason only) and the path clipping, and it starts with the method name as Go doc convention requires.
