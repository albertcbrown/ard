# Plan for #542

## Implementation

### Steps
1. `internal/janitor/janitor.go` line 27, const block (`Name`, `Retention`, `Interval`, `Period`): add a block comment directly above `const (`, e.g. `// Name, Retention, Interval and Period configure the janitor loop: its loop name, how long an issue stays closed before pruning, how often it wakes and how often it works.` Keep the existing per-constant comments; do not change values. A block comment documents every name in it.
2. Same file, line 71: add `// Name returns the loop name, Name.` above `func (j *Janitor) Name() string`. Because the two one-line methods share adjacent lines, put each on its own line preceded by its comment (gofmt keeps this valid).
3. Same file, line 72: add `// Interval returns how often the loop wakes, Interval; the resolved config is not consulted.` above `func (j *Janitor) Interval(...)`.
4. Run `make fmt`, then `make lint test`.

### Network inputs
None.

### Test plan
- No new tests: comment-only change, no behaviour change.
- Run `make lint test`, or `go test ./internal/janitor/...`; existing janitor tests must pass unchanged.
- Re-run the docs scanner if available: the three findings should disappear.

### Risk
Low. Comments only; no protected paths, interfaces, migrations or concurrency touched.

### Size
S. Files touched: `internal/janitor/janitor.go`.
