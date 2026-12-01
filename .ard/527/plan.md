# Plan for #527

## Implementation

### Steps
1. `internal/github/fake/fake.go` (~line 819): add above `func (f *Fake) CreateIssue` a comment starting `// CreateIssue ...`: creates an issue authored by the fake's actor, seeds the next number, ensures and applies each deduplicated label with a "labeled" timeline event, and returns a copy.
2. `internal/github/fake/fake.go` (~line 933): add above `CreateLabel` a comment starting `// CreateLabel ...`: registers a label, defaulting the color to "ededed", and returns an error wrapping `github.ErrConflict` if the name exists.
3. `internal/github/fake/fake.go` (~line 996): add above `CreatePR` a comment starting `// CreatePR ...`: opens a PR (draft if requested, merge state "draft" else "clean"), requires head and base, records the head branch, and returns a copy.
Comment-only change; the build is unaffected after each step.

### Network inputs
None.

### Test plan
- No new tests; behaviour is unchanged.
- Run `make lint test` (per CLAUDE.md) and `gofmt -l internal/github/fake`.
- Check that each of the three declarations has a comment directly above it starting with its name, and that the docs scanner no longer reports them.

### Risk
Low: comments only; no protected paths, interfaces or behaviour touched.

### Size
S (about 6 changed lines). Files: `internal/github/fake/fake.go`.
