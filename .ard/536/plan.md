# Plan for #536

## Implementation

### Steps
1. `internal/github/fake/fake.go` (above `func (f *Fake) UpdateIssue`, ~line 835): add `// UpdateIssue applies the non-nil title and body fields of u to issue n and, when u.State is set, closes it (reason defaults to completed) or reopens it, recording a timeline event; it wraps github.ErrNotFound for an unknown issue and rejects any other state.`
2. Same file (above `UpdateLabel`, ~line 949): add `// UpdateLabel renames or recolours the label called name; an empty l.Name or l.Color keeps the old value. A rename is applied to every issue carrying the label. It wraps github.ErrNotFound if the label does not exist.`
3. Same file (above `UpdateBranch`, ~line 1080): add `// UpdateBranch simulates merging the base branch into pull request n's head. It wraps github.ErrNotFound for a non-PR, and github.ErrConflict when expectedHeadSHA is stale or the merge state is dirty; on success the head SHA changes and the merge state becomes clean.`
Comments only; no behaviour change. Check the line numbers again before editing, since they may have shifted.

### Network inputs
None.

### Test plan
No new tests; the change is comments only. Run `gofmt -l internal/github/fake` (expect no output), then `make lint test`. The docs scanner should no longer report the three fingerprints.

### Risk
Low: comments only, no public interface or protected path touched.

### Size
S, one file: internal/github/fake/fake.go (about 3 changed lines).
