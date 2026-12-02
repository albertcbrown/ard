# Plan for #549

## Implementation

### Steps
1. `internal/scanner/stale/stale.go` (const block at line ~21, existing symbols `Name`, `Interval`, `Marker`): add a doc comment directly above `const (` starting with the first name, e.g. `// Name is the scanner's name, Interval is how often the loop runs, and Marker tags the closing comment (see below).` A block comment documents every name in it. Keep the existing `Marker` comment. Reason: the docs scanner reports an undocumented exported const block. No behaviour change.

### Network inputs
None.

### Test plan
- No new tests; comment-only change.
- Run `make lint test`; both must pass. Re-running the docs scanner should no longer report `docs:undoc:internal/scanner/stale:Name`.

### Risk
Low: comment only, no protected paths, no interface changes.

### Size
S: one file, `internal/scanner/stale/stale.go`, about 2 changed lines.
