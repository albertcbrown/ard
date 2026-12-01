# Plan for #505

## Implementation

### Steps
1. `internal/executor/executor.go` (const block starting `Prepared`, around line 154, directly after `type State string`): add a comment directly above `const (` that starts with a name, e.g. `// The State values below are the lifecycle states of a job, from Prepared to Gone.` Go convention: a block comment documents every name in it. No code change. Reason: clears the docs scanner finding.

### Network inputs
None.

### Test plan
- No new tests; behaviour is unchanged.
- Run `make lint test` (per CLAUDE.md) and `gofmt -l internal/executor`; expect clean.
- Confirm the docs scanner no longer reports `docs:undoc:internal/executor:Prepared`.

### Risk
Low. Comment-only change; no protected paths, interfaces, migrations or concurrency.

### Size
S. Files touched: `internal/executor/executor.go` (about 2 lines).
