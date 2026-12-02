# Plan for #528

## Implementation

### Steps
1. `internal/github/fake/fake.go`, above `func (f *Fake) GetApp` (line ~774): add `// GetApp returns the app data set with SetApp for slug, or one built from the registered app id, and wraps github.ErrNotFound when slug is unknown.` Reason: exported method lacks a doc comment.
2. Same file, above `func (f *Fake) CreateReview` (line ~1055): add `// CreateReview records a COMMENTED review, plus its inline comments, on pull request n and returns the review id; it wraps github.ErrNotFound when n is not a pull request.`
3. Same file, above `func (f *Fake) DeleteBranch` (line ~1153): add `// DeleteBranch removes branch from the fake's branch set; deleting a branch that does not exist is not an error.`
Comments only; no code change, so the build passes after each step.

### Network inputs
None.

### Test plan
- No new tests; behaviour is unchanged.
- Run `make lint test` (includes `go test ./internal/github/...`); confirm the docs scanner no longer reports the three findings, and `gofmt` is clean (`make fmt`).

### Risk
Low. Comments only, in a test-support package; no protected paths, interfaces, migrations or concurrency touched.

### Size
S. Files touched: `internal/github/fake/fake.go` (about 3 lines).
