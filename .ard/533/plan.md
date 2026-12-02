# Plan for #533

## Implementation

### Steps
1. In `internal/github/fake/fake.go`, add a doc comment directly above `func (f *Fake) ListReviewComments` (line ~701) starting "ListReviewComments returns a copy of the review comments recorded for item n, or an error if the item is unknown or a fault is injected." Match the style of neighbouring comments; verify the wording against the method body.
2. Same file, above `func (f *Fake) ListReviews` (~714): comment starting "ListReviews returns ..." describing the reviews recorded for item n.
3. Same file, above `func (f *Fake) ListRulesets` (~789): comment starting "ListRulesets returns ..." describing the rulesets the fake holds.
4. Change only these three methods; other undocumented methods belong to other scanner groups. No behaviour change.

### Network inputs
None.

### Test plan
- No new tests; comment-only change.
- Run `make lint test`; both must pass.
- Check: `go doc ./internal/github/fake Fake.ListReviews` shows the comment, likewise for the other two.

### Risk
Low. Comment-only, not under protected paths, no interface or behaviour change.

### Size
S. Files touched: `internal/github/fake/fake.go`.
