---
role: eng-review
status: done
attempt: 1
verdict: approve
---
The change adds doc comments to Live.UpdateLabel and Live.UpdatePR and changes no code. Both comments match the code, so this is approved.

## Checks
- Lint: `make lint` was not run because the change is comment-only. `gofmt -l internal/effects` is clean and `go build ./internal/effects/` succeeds.
- Diff coverage: skipped; the change adds no code lines.
- The UpdatePR comment matches the code: `bad` rejects n <= 0, and a nil Title or Body means it is not set.

## Previous findings
- The previous review had no findings.
