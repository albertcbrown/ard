# Plan for #552

## Implementation

### Steps
1. `internal/state/scannerdb/findings.go`, line 18: add a doc comment directly above `const (` that starts with the name of the first constant, for example `// StatusOpen, StatusGone and StatusFixed are the values of Status: a finding is open while a scan reports it, gone once a scan stops reporting it or a human ticks it, and fixed once its issue closes as completed.` A comment on the block documents every name in it. No code changes.

### Network inputs
None.

### Test plan
- No new tests; behaviour is unchanged.
- Run `make lint test` (from CLAUDE.md and the Makefile) and confirm it passes.
- Optionally run `go vet ./internal/state/scannerdb/` and re-run the docs scanner to confirm the finding for `StatusOpen` is gone.

### Risk
Low. A comment-only change in one file. It touches no protected path, public interface, migration, security-sensitive code or concurrency.

### Size
S. One file touched: `internal/state/scannerdb/findings.go`, about 3 changed lines.
