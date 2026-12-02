# Plan for #534

## Implementation

### Steps
1. `internal/github/fake/fake.go:608`: add above `func (f *Fake) ListTimeline` a comment starting "ListTimeline returns a copy of the timeline events recorded for issue or PR n, or an error wrapping github.ErrNotFound when n does not exist." Reason: the docs scanner flags it as undocumented.
2. `internal/github/fake/fake.go:1037`: add above `func (f *Fake) MarkReady` a comment starting "MarkReady takes pull request n out of draft, moving a draft merge state to clean. It returns an error wrapping github.ErrNotFound when n is not a PR."
3. `internal/github/fake/fake.go:1101`: add above `func (f *Fake) MergePR` a comment starting "MergePR merges pull request n when in.SHA matches the head. It fails with github.ErrConflict when the head moved, github.ErrNotMergeable when the PR is closed, draft, dirty, blocked or of unknown mergeability, and github.ErrNotFound when n is not a PR. Merging into main closes issues named by Closes lines."
Comment-only changes; the build passes after each. Re-check line numbers first, since they may drift.

### Network inputs
None.

### Test plan
- No new test: comments only. Run `make lint test`; `go build ./...` and `go vet ./internal/github/fake` must pass.
- Re-run the docs scanner if available; the three findings should clear.

### Risk
Low. Comments only; no protected paths, interfaces or behaviour touched.

### Size
S, one file: internal/github/fake/fake.go (about 12 added lines).
