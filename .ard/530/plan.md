# Plan for #530

## Implementation

### Steps
1. `internal/github/fake/fake.go`, above `func (f *Fake) Identity` (line 481): add `// Identity returns the fake's configured actor, or the injected read error.` Reason: the doc must start with the method name.
2. Same file, above `func (f *Fake) GetPermission` (line 635): add `// GetPermission returns the permission recorded for login, or Level "none" when none was set.`
3. Same file, above `func (f *Fake) GetVariable` (line 807): add `// GetVariable returns the value of the named repository variable and whether it exists.`
4. Run `make fmt lint test`. Comments only; no behaviour change.

### Network inputs
None.

### Test plan
No new tests; comments only. Run `make lint test` (existing tests in internal/github/fake must still pass). Re-run the docs scanner if available to confirm the three findings clear.

### Risk
Low: comment-only change in a test fake, no protected paths or interfaces touched.

### Size
S: one file, `internal/github/fake/fake.go`, about 3 lines added.
