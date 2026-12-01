# Plan for #526

## Implementation

### Steps
1. `internal/github/fake/fake.go:761`: add above `func (f *Fake) AppID` the comment `// AppID returns the numeric id registered for slug in the fake's app table, or an error wrapping github.ErrNotFound when there is none.`
2. `internal/github/fake/fake.go:892`: add above `func (f *Fake) AddLabels` the comment `// AddLabels adds the labels that the issue or pull request n does not already have, ignoring duplicates, and records the change in the timeline. An unknown n is an error wrapping github.ErrNotFound.` Check the body first so the text matches what it does.
3. `internal/github/fake/fake.go:979`: add above `func (f *Fake) CreateComment` the comment `// CreateComment appends a comment with body, authored by the fake's actor, to issue n, records a "commented" timeline event and returns the comment.`
Comments only, no code change. Line numbers are from the current file and may shift.

### Network inputs
None.

### Test plan
- No new tests: behaviour does not change.
- Run `make lint test`. Also run `go doc ./internal/github/fake Fake.AppID` to confirm each comment is picked up.
- Failure case: a comment that does not start with the method name fails the docs scan.

### Risk
Low. Comments only, no protected paths or interfaces touched.

### Size
S. Files: internal/github/fake/fake.go (about 6 lines).
