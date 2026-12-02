# Plan for #531

## Implementation

### Steps
1. `internal/github/fake/fake.go`, above `func (f *Fake) ListComments` (line 588): add `// ListComments returns the comments on issue n in creation order, skipping those created before since when since is non-zero. It fails when n is unknown or a fault is injected.` Reason: exported method lacks a doc comment.
2. Same file, above `func (f *Fake) ListCheckRuns` (line 743): add `// ListCheckRuns returns a copy of the check runs recorded for commit sha, or none when there are none.`
3. Same file, above `func (f *Fake) ListCommitStatuses` (line 752): add `// ListCommitStatuses returns a copy of the commit statuses recorded for commit sha, or none when there are none.`
Comments only; behaviour is unchanged. Check the wording against `beginRead` first so the "fault injected" claim is accurate, and drop it if not.

### Network inputs
None.

### Test plan
No new tests; comment-only change. Run `make lint test` (must pass) and confirm the docs scanner no longer reports the three findings. Failure case: gofmt or lint complaints about comment form (each comment must start with the method name).

### Risk
Low. Comments only; no protected paths, interfaces, migrations or concurrency touched.

### Size
S. Files: `internal/github/fake/fake.go`.
