# Plan for #548

## Implementation

### Steps
1. In `internal/scanner/stale/stale.go` (lines 65-66), split the two one-line methods' declarations and add a doc comment directly above each, keeping the bodies unchanged (gofmt may keep them on one line):
   - `// Name returns the loop name, Name.` above `func (c *Closer) Name() string`.
   - `// Interval returns how often the loop ticks, the package constant Interval; the resolved config is not consulted.` above `func (c *Closer) Interval(*config.Resolved) time.Duration`.
2. Same file, line 71: add `// Tick runs one stale-close pass using the environment's logger and resolved config.` above `func (c *Closer) Tick(ctx context.Context, env controller.Env) error`.
3. Run `make fmt` and `make lint test`.

Comments only; no behaviour change.

### Network inputs
None.

### Test plan
- No new tests: comment-only change. Run `make lint test`; existing tests in `internal/scanner/stale` must pass unchanged.
- Check: the docs scanner no longer reports the three `Closer.*` findings.

### Risk
Low. Comments only; no protected paths, interfaces, migrations or concurrency touched.

### Size
S. Files: `internal/scanner/stale/stale.go`.
