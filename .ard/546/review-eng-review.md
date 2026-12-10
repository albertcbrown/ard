---
role: eng-review
status: done
attempt: 1
verdict: approve
---
The change adds a doc comment to `ScanError.Error`. It matches the switch order (timeout, decode errors, wrapped error, exit status). Approved.

## Checks
- Lint: `gofmt -l internal/scanner` reports nothing. I did not run `make lint`; the change is comment-only.
- Diff coverage: skipped; the change adds no code lines.

## Previous findings
The previous report had no findings.
