# Plan for #532

## Implementation

### Steps
1. `internal/github/fake/fake.go`, above `func (f *Fake) ListLabels` (line 621): add `// ListLabels returns every seeded label, sorted by name.`
2. Same file, above `func (f *Fake) ListPRs` (line 660): add `// ListPRs returns the seeded pull requests, oldest (lowest number) first. An empty State means open; Head and Base filter on the branch refs. MergedBy is cleared, as GitHub omits it from lists.`
3. Same file, above `func (f *Fake) ListPRFiles` (line 688): add `// ListPRFiles returns a copy of the files seeded for pull request n, or an error wrapping github.ErrNotFound when n is missing or not a PR.`
No code behaviour changes.

### Network inputs
None.

### Test plan
- No new tests; comments only. Run `make lint test` (must pass), and confirm the three findings clear on a docs scan (`go doc ./internal/github/fake Fake.ListPRs` shows the text).
- Edge: each comment starts with the method name and sits directly above the declaration, with no blank line.

### Risk
Low. Comments in a test-support file; no protected paths, interfaces, migrations or concurrency touched.

### Size
S. Files touched: `internal/github/fake/fake.go` (about 3 to 5 lines).
